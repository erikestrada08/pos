package auth

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

type SessionService struct {
	ctx           context.Context
	store         *Store
	activeSession *ActiveSession
}

func NewSessionService(store *Store, activeSession *ActiveSession) *SessionService {
	return &SessionService{store: store, activeSession: activeSession}
}

func (service *SessionService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *SessionService) Store(request StoreSessionRequest) (SessionResource, error) {
	service.activeSession.end()
	if err := request.validate(); err != nil {
		return SessionResource{}, err
	}
	snapshot, err := service.authenticate(service.ctx, request)
	if err != nil {
		return SessionResource{}, err
	}
	service.activeSession.start(snapshot)
	return toSessionResource(snapshot), nil
}

func (service *SessionService) authenticate(ctx context.Context, request StoreSessionRequest) (sessionSnapshot, error) {
	user, err := service.findUserWithMatchingPin(ctx, request)
	if err != nil {
		return sessionSnapshot{}, err
	}
	return service.buildSessionSnapshot(ctx, user)
}

func (service *SessionService) findUserWithMatchingPin(ctx context.Context, request StoreSessionRequest) (User, error) {
	user, err := service.store.FindActiveUserByDocumentNumber(ctx, request.trimmedDocumentNumber())
	if err != nil {
		return User{}, err
	}
	if !pinMatches(user.PinHash, request.Pin) {
		return User{}, ErrInvalidCredentials
	}
	return user, nil
}

func pinMatches(pinHash string, pin string) bool {
	return bcrypt.CompareHashAndPassword([]byte(pinHash), []byte(pin)) == nil
}

func (service *SessionService) buildSessionSnapshot(ctx context.Context, user User) (sessionSnapshot, error) {
	permissionCodes, err := service.store.FindPermissionCodesByRoleID(ctx, user.RoleID)
	if err != nil {
		return sessionSnapshot{}, err
	}
	setting, err := service.store.FindSessionSetting(ctx)
	return sessionSnapshot{user: user, permissionCodes: permissionCodes, setting: setting}, err
}

func (service *SessionService) Show() (SessionResource, error) {
	snapshot, err := service.activeSession.current()
	if err != nil {
		return SessionResource{}, err
	}
	return toSessionResource(snapshot), nil
}

func (service *SessionService) Update() error {
	_, err := service.activeSession.touch()
	return err
}

func (service *SessionService) Destroy() {
	service.activeSession.end()
}
