package logout

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/domain/user"
)

var (
	userID    = uuid.MustParse("01900000-0000-7000-8000-000000000002")
	sessionID = uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	fixedNow  = time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
)

func TestLogoutRevokesTheCallersSession(t *testing.T) {
	sessions := &fakeSessions{exists: true}
	users := &fakeLogoutUsers{}
	svc := newLogout(t, sessions, users)
	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if sessions.revokedUser != userID || sessions.revokedSession != sessionID || !sessions.revokedAt.Equal(fixedNow) {
		t.Fatalf("revoke = %s %s %s", sessions.revokedUser, sessions.revokedSession, sessions.revokedAt)
	}
	if users.logoutID != userID || !users.logoutAt.Equal(fixedNow) {
		t.Fatalf("last_logout = %s %s", users.logoutID, users.logoutAt)
	}
}

func TestLogoutOfAnUnknownSessionDoesNotRevoke(t *testing.T) {
	sessions := &fakeSessions{}
	users := &fakeLogoutUsers{}
	svc := newLogout(t, sessions, users)
	err := svc.Logout(context.Background(), userID, sessionID)
	if !errors.Is(err, ErrSessionNotFound) || sessions.revokedUser != uuid.Nil {
		t.Fatalf("error %v revoked %s", err, sessions.revokedUser)
	}
	if users.logoutID != uuid.Nil {
		t.Fatalf("must not touch last_logout: %s", users.logoutID)
	}
}

func TestLogoutRejectsANilSessionID(t *testing.T) {
	sessions := &fakeSessions{exists: true}
	svc := newLogout(t, sessions, &fakeLogoutUsers{})
	err := svc.Logout(context.Background(), userID, uuid.Nil)
	if !errors.Is(err, domain.ErrInvalidSessionID) || sessions.revokedUser != uuid.Nil {
		t.Fatalf("error %v", err)
	}
}

func TestLogoutRepeatAfterRevokeSucceeds(t *testing.T) {
	sessions := &fakeSessions{exists: true}
	svc := newLogout(t, sessions, &fakeLogoutUsers{})
	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatalf("repeat: %v", err)
	}
}

func TestLogoutCallsSessionTerminatorAfterRevoke(t *testing.T) {
	sessions := &fakeSessions{exists: true}
	svc := newLogout(t, sessions, &fakeLogoutUsers{})
	term := &fakeTerminator{}
	svc.SetSessionTerminator(term)
	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatal(err)
	}
	if term.userID != userID || term.sessionID != sessionID || term.calls != 1 {
		t.Fatalf("terminator calls=%d user=%s session=%s", term.calls, term.userID, term.sessionID)
	}
}

func TestLogoutNilTerminatorSafe(t *testing.T) {
	sessions := &fakeSessions{exists: true}
	svc := newLogout(t, sessions, &fakeLogoutUsers{})
	svc.SetSessionTerminator(nil)
	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatal(err)
	}
}

func TestLogoutSkipsTerminatorWhenSessionMissing(t *testing.T) {
	sessions := &fakeSessions{}
	svc := newLogout(t, sessions, &fakeLogoutUsers{})
	term := &fakeTerminator{}
	svc.SetSessionTerminator(term)
	err := svc.Logout(context.Background(), userID, sessionID)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("err=%v", err)
	}
	if term.calls != 0 {
		t.Fatalf("terminator calls=%d", term.calls)
	}
}

func TestLogoutTerminatorErrorDoesNotFailLogout(t *testing.T) {
	sessions := &fakeSessions{exists: true}
	svc := newLogout(t, sessions, &fakeLogoutUsers{})
	svc.SetSessionTerminator(&fakeTerminator{err: errors.New("disconnect failed")})
	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatalf("logout must succeed: %v", err)
	}
}

func newLogout(t *testing.T, sessions *fakeSessions, users *fakeLogoutUsers) *Service {
	t.Helper()
	svc, err := NewService(sessions, users, passTx{})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	svc.now = func() time.Time { return fixedNow }
	return svc
}

type passTx struct{}

func (passTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (passTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeSessions struct {
	exists         bool
	revokedUser    uuid.UUID
	revokedSession uuid.UUID
	revokedAt      time.Time
}

func (f *fakeSessions) Insert(context.Context, refreshtoken.TokenFamily) error { return nil }
func (f *fakeSessions) Get(context.Context, uuid.UUID) (refreshtoken.TokenFamily, error) {
	return refreshtoken.TokenFamily{}, refreshtoken.ErrFamilyNotFound
}
func (f *fakeSessions) IncrementAbuse(context.Context, uuid.UUID) (int, error) { return 0, nil }
func (f *fakeSessions) ResetAbuse(context.Context, uuid.UUID) error            { return nil }
func (f *fakeSessions) ExistsByUserAndSession(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return f.exists, nil
}
func (f *fakeSessions) Revoke(context.Context, uuid.UUID, time.Time, string) error { return nil }
func (f *fakeSessions) RevokeAllByUserID(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (f *fakeSessions) RevokeAllForDisabledAccount(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (f *fakeSessions) RevokeByUserAndSession(_ context.Context, userID, sessionID uuid.UUID, at time.Time) error {
	f.revokedUser = userID
	f.revokedSession = sessionID
	f.revokedAt = at
	return nil
}

type fakeLogoutUsers struct {
	logoutID uuid.UUID
	logoutAt time.Time
}

func (f *fakeLogoutUsers) Insert(context.Context, user.User) error { return nil }
func (f *fakeLogoutUsers) GetByID(context.Context, uuid.UUID) (user.User, error) {
	return user.User{}, domain.ErrUserNotFound
}
func (f *fakeLogoutUsers) GetByUsername(context.Context, string) (user.User, error) {
	return user.User{}, domain.ErrUserNotFound
}
func (f *fakeLogoutUsers) GetByIDForUpdate(context.Context, uuid.UUID) (user.User, error) {
	return user.User{}, domain.ErrUserNotFound
}
func (f *fakeLogoutUsers) Update(context.Context, user.User) error { return nil }
func (f *fakeLogoutUsers) List(context.Context, user.ListFilter) ([]user.User, int, error) {
	return nil, 0, nil
}
func (f *fakeLogoutUsers) TouchLastActivity(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (f *fakeLogoutUsers) TouchLastLogout(_ context.Context, id uuid.UUID, at time.Time) error {
	f.logoutID = id
	f.logoutAt = at
	return nil
}
func (f *fakeLogoutUsers) SetPresence(context.Context, uuid.UUID, bool, time.Time) error {
	return nil
}

type fakeTerminator struct {
	calls     int
	userID    uuid.UUID
	sessionID uuid.UUID
	err       error
}

func (f *fakeTerminator) DisconnectSession(_ context.Context, userID, sessionID uuid.UUID) error {
	f.calls++
	f.userID = userID
	f.sessionID = sessionID
	return f.err
}
