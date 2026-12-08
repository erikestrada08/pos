package auth

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const decoyPinHash = "$2a$10$q1Q5dThZycwVZsE3mMc3Uu6f.RYJ8TKYzonHJzBnkZm.CnrfyYSVi"

type PinVerifier interface {
	Matches(pinHash string, pin string) bool
}

type BcryptPinVerifier struct{}

type SessionService struct {
	ctx           context.Context
	store         *Store
	activeSession *ActiveSession
	loginThrottle *LoginThrottle
	pinVerifier   PinVerifier
	decoyPinHash  string
}

func (verifier BcryptPinVerifier) Matches(pinHash string, pin string) bool {
	return bcrypt.CompareHashAndPassword([]byte(pinHash), []byte(pin)) == nil
}

func NewSessionService(store *Store, activeSession *ActiveSession, loginThrottle *LoginThrottle) *SessionService {
	return &SessionService{
		store:         store,
		activeSession: activeSession,
		loginThrottle: loginThrottle,
		pinVerifier:   BcryptPinVerifier{},
		decoyPinHash:  decoyPinHash,
	}
}

func (service *SessionService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *SessionService) Store(request StoreSessionRequest) (SessionResource, error) {
	service.activeSession.end()
	snapshot, err := service.authenticateWithinLimits(service.ctx, request)
	if err != nil {
		return SessionResource{}, err
	}
	service.activeSession.start(snapshot)
	return toSessionResource(snapshot), nil
}

func (service *SessionService) authenticateWithinLimits(ctx context.Context, request StoreSessionRequest) (sessionSnapshot, error) {
	if err := service.ensureLoginIsAllowed(request); err != nil {
		return sessionSnapshot{}, err
	}
	snapshot, err := service.authenticate(ctx, request)
	service.loginThrottle.record(request.trimmedDocumentNumber(), err)
	return snapshot, err
}

func (service *SessionService) ensureLoginIsAllowed(request StoreSessionRequest) error {
	if err := request.validate(); err != nil {
		return err
	}
	return service.loginThrottle.ensureNotLocked(request.trimmedDocumentNumber())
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
	if err != nil && !errors.Is(err, ErrInvalidCredentials) {
		return User{}, err
	}
	isPinCorrect := service.pinVerifier.Matches(service.pinHashOrDecoy(user), request.Pin)
	if err != nil || !isPinCorrect {
		return User{}, ErrInvalidCredentials
	}
	return user, nil
}

func (service *SessionService) pinHashOrDecoy(user User) string {
	if user.PinHash == "" {
		return service.decoyPinHash
	}
	return user.PinHash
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
