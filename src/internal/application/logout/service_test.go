package logout

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/refreshtoken"
)

var (
	userID    = uuid.MustParse("01900000-0000-7000-8000-000000000002")
	sessionID = uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	fixedNow  = time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
)

func TestLogoutRevokesTheCallersSession(t *testing.T) {
	sessions := &fakeSessions{exists: true}
	svc := newLogout(t, sessions)
	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if sessions.revokedUser != userID || sessions.revokedSession != sessionID || !sessions.revokedAt.Equal(fixedNow) {
		t.Fatalf("revoke = %s %s %s", sessions.revokedUser, sessions.revokedSession, sessions.revokedAt)
	}
}

func TestLogoutOfAnUnknownSessionDoesNotRevoke(t *testing.T) {
	sessions := &fakeSessions{}
	svc := newLogout(t, sessions)
	err := svc.Logout(context.Background(), userID, sessionID)
	if !errors.Is(err, ErrSessionNotFound) || sessions.revokedUser != uuid.Nil {
		t.Fatalf("error %v revoked %s", err, sessions.revokedUser)
	}
}

func TestLogoutRejectsANilSessionID(t *testing.T) {
	sessions := &fakeSessions{exists: true}
	svc := newLogout(t, sessions)
	err := svc.Logout(context.Background(), userID, uuid.Nil)
	if !errors.Is(err, domain.ErrInvalidSessionID) || sessions.revokedUser != uuid.Nil {
		t.Fatalf("error %v", err)
	}
}

func TestLogoutRepeatAfterRevokeSucceeds(t *testing.T) {
	sessions := &fakeSessions{exists: true}
	svc := newLogout(t, sessions)
	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Logout(context.Background(), userID, sessionID); err != nil {
		t.Fatalf("repeat: %v", err)
	}
}

func newLogout(t *testing.T, sessions *fakeSessions) *Service {
	t.Helper()
	svc, err := NewService(sessions, passTx{})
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
