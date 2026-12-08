package auth

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"pos/internal/database/databasetest"
	"pos/internal/domain"
)

const (
	testPin                = "1234"
	activeDocumentNumber   = "1000000101"
	inactiveDocumentNumber = "1000000102"
	deletedDocumentNumber  = "1000000103"
	emptyRoleDocument      = "1000000104"

	roleFixtures = `
		INSERT INTO role (id, name) VALUES (101, 'Cajero jefe prueba'), (102, 'Rol vacío prueba');
		INSERT INTO role_permission (role_id, permission_id) SELECT 101, id FROM permission;`

	userFixtures = `
		INSERT INTO user (id, role_id, document_number, full_name, pin_hash, is_active, deleted_at) VALUES
			(101, 101, '1000000101', 'Juan Pérez Gómez', ?1, 1, NULL),
			(102, 101, '1000000102', 'Inactivo Prueba', ?1, 0, NULL),
			(103, 101, '1000000103', 'Eliminado Prueba', ?1, 1, '2026-01-01T00:00:00.000Z'),
			(104, 102, '1000000104', 'Sin Permisos', ?1, 1, NULL);`

	setIdleTimeoutToTenMinutes = `UPDATE session_setting SET idle_timeout_minutes = 10`
	disableLockOnSuspend       = `UPDATE session_setting SET lock_on_suspend = 0`
)

var allPermissionCodes = []string{"sale.create", "shift.open", "shift.close", "cash_movement.manage", "sale_return.manage", "user.manage"}

type fakeClock struct {
	now time.Time
}

func (clock *fakeClock) Now() time.Time {
	return clock.now
}

func (clock *fakeClock) advance(duration time.Duration) {
	clock.now = clock.now.Add(duration)
}

type recordingNotifier struct {
	reasons []string
}

func (notifier *recordingNotifier) NotifySessionLocked(ctx context.Context, reason string) {
	notifier.reasons = append(notifier.reasons, reason)
}

type authFixture struct {
	store         *Store
	clock         *fakeClock
	activeSession *ActiveSession
	service       *SessionService
	reader        *ActingUserReader
}

func openAuth(t *testing.T, extraStatements ...string) authFixture {
	t.Helper()
	testDatabase := databasetest.OpenMigrated(t)
	databasetest.Exec(t, testDatabase, roleFixtures)
	pinHash, err := bcrypt.GenerateFromPassword([]byte(testPin), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash pin: %v", err)
	}
	if _, err := testDatabase.Exec(userFixtures, string(pinHash)); err != nil {
		t.Fatalf("insert users: %v", err)
	}
	for _, statement := range extraStatements {
		databasetest.Exec(t, testDatabase, statement)
	}
	clock := &fakeClock{now: time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)}
	activeSession := NewActiveSession(clock)
	store := NewStore(testDatabase)
	service := NewSessionService(store, activeSession, NewLoginThrottle(clock))
	service.SetContext(context.Background())
	return authFixture{store: store, clock: clock, activeSession: activeSession, service: service, reader: NewActingUserReader(activeSession)}
}

func (fixture authFixture) login(t *testing.T, documentNumber string) SessionResource {
	t.Helper()
	session, err := fixture.service.Store(StoreSessionRequest{DocumentNumber: documentNumber, Pin: testPin})
	if err != nil {
		t.Fatalf("login %s: %v", documentNumber, err)
	}
	return session
}

func TestStoreSessionRequestValidation(t *testing.T) {
	cases := []struct {
		request  StoreSessionRequest
		expected error
	}{
		{StoreSessionRequest{DocumentNumber: "", Pin: "1234"}, ErrDocumentRequired},
		{StoreSessionRequest{DocumentNumber: "   ", Pin: "1234"}, ErrDocumentRequired},
		{StoreSessionRequest{DocumentNumber: "12a45", Pin: "1234"}, ErrDocumentInvalidFormat},
		{StoreSessionRequest{DocumentNumber: "1234", Pin: "1234"}, ErrDocumentInvalidFormat},
		{StoreSessionRequest{DocumentNumber: "1234567890123456", Pin: "1234"}, ErrDocumentInvalidFormat},
		{StoreSessionRequest{DocumentNumber: " 12345 ", Pin: "1234"}, nil},
		{StoreSessionRequest{DocumentNumber: "123456789012345", Pin: "1234"}, nil},
		{StoreSessionRequest{DocumentNumber: "10001", Pin: "123"}, ErrPinInvalidFormat},
		{StoreSessionRequest{DocumentNumber: "10001", Pin: "12345"}, ErrPinInvalidFormat},
		{StoreSessionRequest{DocumentNumber: "10001", Pin: "12a4"}, ErrPinInvalidFormat},
		{StoreSessionRequest{DocumentNumber: "10001", Pin: "١٢٣٤"}, ErrPinInvalidFormat},
		{StoreSessionRequest{DocumentNumber: "10001", Pin: "0000"}, nil},
		{StoreSessionRequest{DocumentNumber: "10001", Pin: "9999"}, nil},
	}
	for _, testCase := range cases {
		if err := testCase.request.validate(); !errors.Is(err, testCase.expected) {
			t.Errorf("request %+v: got %v, want %v", testCase.request, err, testCase.expected)
		}
	}
}

func TestUserResourceComputesInitials(t *testing.T) {
	resource := toUserResource(User{ID: 1, FullName: "Juan Pérez Gómez", RoleName: "Cajero jefe"})
	if resource.Initials != "JP" {
		t.Fatalf("initials = %q, want JP", resource.Initials)
	}
}

func TestStoreFindsOnlyActiveUsers(t *testing.T) {
	fixture := openAuth(t)
	user, err := fixture.store.FindActiveUserByDocumentNumber(context.Background(), activeDocumentNumber)
	if err != nil || user.ID != 101 || user.RoleName != "Cajero jefe prueba" || user.PinHash == "" {
		t.Fatalf("got %+v, %v", user, err)
	}
	for _, documentNumber := range []string{inactiveDocumentNumber, deletedDocumentNumber, "no-existe"} {
		if _, err := fixture.store.FindActiveUserByDocumentNumber(context.Background(), documentNumber); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("%s: got %v", documentNumber, err)
		}
	}
}

func TestStoreFindsPermissionCodesOfRole(t *testing.T) {
	fixture := openAuth(t)
	permissionCodes, err := fixture.store.FindPermissionCodesByRoleID(context.Background(), 101)
	if err != nil || !slices.Equal(permissionCodes, allPermissionCodes) {
		t.Fatalf("got %v, %v", permissionCodes, err)
	}
	emptyPermissionCodes, err := fixture.store.FindPermissionCodesByRoleID(context.Background(), 102)
	if err != nil || emptyPermissionCodes == nil || len(emptyPermissionCodes) != 0 {
		t.Fatalf("got %v, %v", emptyPermissionCodes, err)
	}
}

func TestStoreFindsDefaultSessionSetting(t *testing.T) {
	setting, err := openAuth(t).store.FindSessionSetting(context.Background())
	if err != nil || setting != (SessionSetting{IdleTimeoutMinutes: 5, LockOnSuspend: true}) {
		t.Fatalf("got %+v, %v", setting, err)
	}
}

func TestActiveSessionStartsTouchesAndExpires(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)}
	activeSession := NewActiveSession(clock)
	if _, err := activeSession.current(); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("before start: got %v", err)
	}
	activeSession.start(sessionSnapshot{user: User{ID: 7}, setting: SessionSetting{IdleTimeoutMinutes: 5}})
	clock.advance(4 * time.Minute)
	if _, err := activeSession.touch(); err != nil {
		t.Fatalf("touch: %v", err)
	}
	clock.advance(4 * time.Minute)
	if snapshot, err := activeSession.current(); err != nil || snapshot.user.ID != 7 {
		t.Fatalf("after touch: got %+v, %v", snapshot, err)
	}
	clock.advance(time.Minute)
	if _, err := activeSession.current(); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("after five idle minutes: got %v", err)
	}
	if _, err := activeSession.touch(); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("touch after expiry: got %v", err)
	}
}

func TestLoginWithCorrectCredentials(t *testing.T) {
	session := openAuth(t).login(t, " "+activeDocumentNumber+" ")
	expectedUser := UserResource{ID: 101, FullName: "Juan Pérez Gómez", Initials: "JP", RoleName: "Cajero jefe prueba"}
	if session.User != expectedUser || session.IdleTimeoutMinutes != 5 || !session.LockOnSuspend {
		t.Fatalf("got %+v", session)
	}
	if !slices.Equal(session.Permissions, allPermissionCodes) {
		t.Fatalf("permissions %v", session.Permissions)
	}
}

func TestLoginWithRoleWithoutPermissions(t *testing.T) {
	session := openAuth(t).login(t, emptyRoleDocument)
	if session.Permissions == nil || len(session.Permissions) != 0 {
		t.Fatalf("permissions %v", session.Permissions)
	}
}

func TestLoginReadsIdleTimeoutFromDatabase(t *testing.T) {
	if session := openAuth(t, setIdleTimeoutToTenMinutes).login(t, activeDocumentNumber); session.IdleTimeoutMinutes != 10 {
		t.Fatalf("idle timeout %d", session.IdleTimeoutMinutes)
	}
}

func TestLoginRejectsWrongPinAndUnknownInactiveOrDeletedUsersWithTheSameError(t *testing.T) {
	fixture := openAuth(t)
	requests := []StoreSessionRequest{
		{DocumentNumber: activeDocumentNumber, Pin: "9999"},
		{DocumentNumber: "9999999999", Pin: testPin},
		{DocumentNumber: inactiveDocumentNumber, Pin: testPin},
		{DocumentNumber: deletedDocumentNumber, Pin: testPin},
	}
	for _, request := range requests {
		if _, err := fixture.service.Store(request); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("request %+v: got %v", request, err)
		}
	}
	if _, err := fixture.service.Show(); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("a failed login left a session: %v", err)
	}
}

func TestShowWithoutSession(t *testing.T) {
	_, err := openAuth(t).service.Show()
	if !errors.Is(err, ErrSessionRequired) || !strings.Contains(err.Error(), "La sesión expiró, inicia sesión") {
		t.Fatalf("got %v", err)
	}
}

func TestShowReturnsTheSameSessionAsLogin(t *testing.T) {
	fixture := openAuth(t)
	loggedIn := fixture.login(t, activeDocumentNumber)
	shown, err := fixture.service.Show()
	if err != nil || shown.User != loggedIn.User || !slices.Equal(shown.Permissions, loggedIn.Permissions) {
		t.Fatalf("got %+v, %v", shown, err)
	}
}

func TestSessionResponsesNeverContainThePinOrItsHash(t *testing.T) {
	fixture := openAuth(t)
	user, err := fixture.store.FindActiveUserByDocumentNumber(context.Background(), activeDocumentNumber)
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	loggedIn := fixture.login(t, activeDocumentNumber)
	shown, err := fixture.service.Show()
	if err != nil {
		t.Fatalf("show: %v", err)
	}
	for _, response := range []SessionResource{loggedIn, shown} {
		payload, err := json.Marshal(response)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if strings.Contains(string(payload), testPin) || strings.Contains(string(payload), user.PinHash) || strings.Contains(strings.ToLower(string(payload)), "pin") {
			t.Fatalf("response leaks the pin: %s", payload)
		}
	}
}

func TestUpdateRenewsAndDestroyEndsTheSession(t *testing.T) {
	fixture := openAuth(t)
	fixture.login(t, activeDocumentNumber)
	fixture.clock.advance(4 * time.Minute)
	if err := fixture.service.Update(); err != nil {
		t.Fatalf("update: %v", err)
	}
	fixture.clock.advance(4 * time.Minute)
	if _, err := fixture.service.Show(); err != nil {
		t.Fatalf("show after update: %v", err)
	}
	fixture.service.Destroy()
	if err := fixture.service.Update(); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("update after destroy: %v", err)
	}
}

func TestActingUserReader(t *testing.T) {
	fixture := openAuth(t)
	if _, err := fixture.reader.FindActingUserWith(context.Background(), domain.PermissionSaleCreate); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("without session: got %v", err)
	}
	fixture.login(t, activeDocumentNumber)
	fixture.clock.advance(4 * time.Minute)
	if userID, err := fixture.reader.FindActingUserWith(context.Background(), domain.PermissionSaleCreate); err != nil || userID != domain.UserID(101) {
		t.Fatalf("active session: got %d, %v", userID, err)
	}
	fixture.clock.advance(4 * time.Minute)
	if _, err := fixture.reader.FindActingUserWith(context.Background(), domain.PermissionSaleReturnManage); err != nil {
		t.Fatalf("the reader did not renew the activity: %v", err)
	}
	fixture.clock.advance(5 * time.Minute)
	if _, err := fixture.reader.FindActingUserWith(context.Background(), domain.PermissionSaleCreate); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("expired session: got %v", err)
	}
}

func TestActingUserReaderRejectsARoleWithoutThePermission(t *testing.T) {
	fixture := openAuth(t)
	fixture.login(t, emptyRoleDocument)
	permissions := []domain.PermissionCode{
		domain.PermissionSaleCreate, domain.PermissionShiftOpen, domain.PermissionShiftClose,
		domain.PermissionCashMovementManage, domain.PermissionSaleReturnManage,
	}
	for _, permission := range permissions {
		if _, err := fixture.reader.FindActingUserWith(context.Background(), permission); !errors.Is(err, ErrPermissionDenied) {
			t.Errorf("%s: got %v, want ErrPermissionDenied", permission, err)
		}
	}
}

func TestSuspendWatcherEndsTheSessionAfterAClockJump(t *testing.T) {
	fixture := openAuth(t)
	fixture.login(t, activeDocumentNumber)
	notifier := &recordingNotifier{}
	watcher := NewSuspendWatcher(fixture.activeSession, fixture.clock, notifier)
	fixture.clock.advance(suspendCheckInterval)
	watcher.checkTick(context.Background())
	if _, err := fixture.service.Show(); err != nil || len(notifier.reasons) != 0 {
		t.Fatalf("a normal tick locked the session: %v, %v", err, notifier.reasons)
	}
	fixture.clock.advance(time.Minute)
	watcher.checkTick(context.Background())
	if _, err := fixture.service.Show(); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("after suspend: got %v", err)
	}
	if !slices.Equal(notifier.reasons, []string{lockReasonSuspend}) {
		t.Fatalf("notified %v", notifier.reasons)
	}
}

func TestSuspendWatcherKeepsTheSessionWhenLockOnSuspendIsOff(t *testing.T) {
	fixture := openAuth(t, disableLockOnSuspend)
	fixture.login(t, activeDocumentNumber)
	notifier := &recordingNotifier{}
	watcher := NewSuspendWatcher(fixture.activeSession, fixture.clock, notifier)
	fixture.clock.advance(time.Minute)
	watcher.checkTick(context.Background())
	if _, err := fixture.service.Show(); err != nil || len(notifier.reasons) != 0 {
		t.Fatalf("got %v, notified %v", err, notifier.reasons)
	}
}

type recordingPinVerifier struct {
	comparedHashes []string
}

func (verifier *recordingPinVerifier) Matches(pinHash string, pin string) bool {
	verifier.comparedHashes = append(verifier.comparedHashes, pinHash)
	return BcryptPinVerifier{}.Matches(pinHash, pin)
}

func (fixture authFixture) failLogins(t *testing.T, documentNumber string, attempts int) {
	t.Helper()
	for attempt := 0; attempt < attempts; attempt++ {
		if _, err := fixture.service.Store(StoreSessionRequest{DocumentNumber: documentNumber, Pin: "9999"}); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("attempt %d: got %v, want ErrInvalidCredentials", attempt+1, err)
		}
	}
}

func TestFifthFailedLoginLocksTheDocument(t *testing.T) {
	fixture := openAuth(t)
	fixture.failLogins(t, activeDocumentNumber, maxFailedAttempts)
	fixture.clock.advance(2 * time.Minute)
	_, err := fixture.service.Store(StoreSessionRequest{DocumentNumber: activeDocumentNumber, Pin: testPin})
	if !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("correct pin while locked: got %v, want ErrTooManyAttempts", err)
	}
	if _, err := fixture.service.Show(); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("a locked login left a session: %v", err)
	}
}

func TestLockEndsAfterFiveMinutesAndResetsTheCount(t *testing.T) {
	fixture := openAuth(t)
	fixture.failLogins(t, activeDocumentNumber, maxFailedAttempts)
	fixture.clock.advance(lockoutDuration)
	fixture.login(t, activeDocumentNumber)
	fixture.failLogins(t, activeDocumentNumber, maxFailedAttempts-1)
	fixture.login(t, activeDocumentNumber)
}

func TestLockOfOneDocumentDoesNotAffectAnother(t *testing.T) {
	fixture := openAuth(t)
	fixture.failLogins(t, inactiveDocumentNumber, maxFailedAttempts)
	fixture.login(t, activeDocumentNumber)
}

func TestInvalidFormatDoesNotCountAsAFailedAttempt(t *testing.T) {
	fixture := openAuth(t)
	for attempt := 0; attempt < maxFailedAttempts; attempt++ {
		if _, err := fixture.service.Store(StoreSessionRequest{DocumentNumber: activeDocumentNumber, Pin: "12"}); !errors.Is(err, ErrPinInvalidFormat) {
			t.Fatalf("got %v", err)
		}
	}
	fixture.login(t, activeDocumentNumber)
}

func TestUnknownDocumentIsComparedAgainstTheDecoyHash(t *testing.T) {
	fixture := openAuth(t)
	verifier := &recordingPinVerifier{}
	fixture.service.pinVerifier = verifier
	fixture.service.decoyPinHash = "decoy-hash-for-test"
	if _, err := fixture.service.Store(StoreSessionRequest{DocumentNumber: "9999999999", Pin: testPin}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("got %v", err)
	}
	if _, err := fixture.service.Store(StoreSessionRequest{DocumentNumber: inactiveDocumentNumber, Pin: testPin}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("got %v", err)
	}
	if !slices.Equal(verifier.comparedHashes, []string{"decoy-hash-for-test", "decoy-hash-for-test"}) {
		t.Fatalf("compared %v, want the decoy hash twice", verifier.comparedHashes)
	}
}

func TestDecoyHashHasTheSameCostAsRealHashes(t *testing.T) {
	cost, err := bcrypt.Cost([]byte(decoyPinHash))
	if err != nil || cost != bcrypt.DefaultCost {
		t.Fatalf("decoy cost = %d (%v), want %d", cost, err, bcrypt.DefaultCost)
	}
}

func TestSessionEndsAfterTwelveHoursEvenWithActivity(t *testing.T) {
	fixture := openAuth(t)
	fixture.login(t, activeDocumentNumber)
	for elapsed := time.Minute; elapsed < maxSessionDuration; elapsed += time.Minute {
		fixture.clock.advance(time.Minute)
		if err := fixture.service.Update(); err != nil {
			t.Fatalf("session ended after %v with activity every minute: %v", elapsed, err)
		}
	}
	if _, err := fixture.reader.FindActingUserWith(context.Background(), domain.PermissionSaleCreate); err != nil {
		t.Fatalf("one minute before 12 hours: got %v", err)
	}
	fixture.clock.advance(time.Minute)
	if _, err := fixture.reader.FindActingUserWith(context.Background(), domain.PermissionSaleCreate); !errors.Is(err, ErrSessionRequired) {
		t.Fatalf("at 12 hours with activity a minute ago: got %v, want ErrSessionRequired", err)
	}
}
