package changepassword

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

func TestChangePassword_WrongPasswordRecordsFailure(t *testing.T) {
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	account := activeUser()
	users := &fakeUsers{row: account}
	svc := newServiceAt(t, users, &fakeSessions{}, now)
	svc.policy.FailureThreshold = 2
	err := svc.ChangePassword(context.Background(), account.ID, "nope", "new-secret")
	if !errors.Is(err, ErrCurrentPasswordInvalid) {
		t.Fatalf("err = %v", err)
	}
	if users.row.FailedAttempts != 1 {
		t.Fatalf("attempts = %d", users.row.FailedAttempts)
	}
}

func TestChangePassword_LockedDoesNotExtendCounter(t *testing.T) {
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	until := now.Add(time.Minute)
	account := activeUser()
	account.FailedAttempts = 5
	account.LockedUntil = &until
	users := &fakeUsers{row: account}
	svc := newServiceAt(t, users, &fakeSessions{}, now)
	err := svc.ChangePassword(context.Background(), account.ID, "old-secret", "new-secret")
	if !errors.Is(err, ErrCurrentPasswordInvalid) {
		t.Fatalf("err = %v", err)
	}
	if users.row.FailedAttempts != 5 {
		t.Fatal("locked counter was extended")
	}
}

func TestChangePassword_Inactive(t *testing.T) {
	account := activeUser()
	account.Status = user.StatusInactive
	users := &fakeUsers{row: account}
	svc := newService(t, users, &fakeSessions{})
	err := svc.ChangePassword(context.Background(), account.ID, "old-secret", "new-secret")
	if !errors.Is(err, ErrAccountNotActive) {
		t.Fatalf("err = %v", err)
	}
}

func TestChangePassword_OldEqualsNew(t *testing.T) {
	account := activeUser()
	users := &fakeUsers{row: account}
	svc := newService(t, users, &fakeSessions{})
	err := svc.ChangePassword(context.Background(), account.ID, "old-secret", "old-secret")
	if !errors.Is(err, domain.ErrInvalidPassword) {
		t.Fatalf("err = %v", err)
	}
}

func TestChangePassword_SuccessRevokesAll(t *testing.T) {
	account := activeUser()
	account.FailedAttempts = 2
	users := &fakeUsers{row: account}
	sessions := &fakeSessions{}
	svc := newService(t, users, sessions)
	if err := svc.ChangePassword(context.Background(), account.ID, "old-secret", "new-secret"); err != nil {
		t.Fatal(err)
	}
	if users.row.PasswordHash != "hashed:new-secret" {
		t.Fatalf("hash = %q", users.row.PasswordHash)
	}
	if users.row.FailedAttempts != 0 || users.row.LockedUntil != nil {
		t.Fatalf("lockout: %+v", users.row)
	}
	if len(sessions.revoked) != 1 || sessions.revoked[0] != account.ID {
		t.Fatalf("revoked = %v", sessions.revoked)
	}
}

func TestChangePassword_CallsUserTerminatorOnSuccess(t *testing.T) {
	account := activeUser()
	svc := newService(t, &fakeUsers{row: account}, &fakeSessions{})
	term := &fakeUserTerminator{}
	svc.SetUserTerminator(term)
	if err := svc.ChangePassword(context.Background(), account.ID, "old-secret", "new-secret"); err != nil {
		t.Fatal(err)
	}
	if term.calls != 1 || term.userID != account.ID {
		t.Fatalf("terminator calls=%d user=%s", term.calls, term.userID)
	}
}

func TestChangePassword_SkipsTerminatorOnWrongPassword(t *testing.T) {
	account := activeUser()
	svc := newService(t, &fakeUsers{row: account}, &fakeSessions{})
	term := &fakeUserTerminator{}
	svc.SetUserTerminator(term)
	err := svc.ChangePassword(context.Background(), account.ID, "nope", "new-secret")
	if !errors.Is(err, ErrCurrentPasswordInvalid) {
		t.Fatalf("err=%v", err)
	}
	if term.calls != 0 {
		t.Fatalf("terminator calls=%d", term.calls)
	}
}

func TestChangePassword_TerminatorErrorDoesNotFailChange(t *testing.T) {
	account := activeUser()
	svc := newService(t, &fakeUsers{row: account}, &fakeSessions{})
	svc.SetUserTerminator(&fakeUserTerminator{err: errors.New("disconnect failed")})
	if err := svc.ChangePassword(context.Background(), account.ID, "old-secret", "new-secret"); err != nil {
		t.Fatalf("change must succeed: %v", err)
	}
}

func TestChangePassword_NotFound(t *testing.T) {
	svc := newService(t, &fakeUsers{}, &fakeSessions{})
	err := svc.ChangePassword(context.Background(), uuid.MustParse("01900000-0000-7000-8000-000000000099"), "old-secret", "new-secret")
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestChangePassword_EmptyPassword(t *testing.T) {
	account := activeUser()
	svc := newService(t, &fakeUsers{row: account}, &fakeSessions{})
	if err := svc.ChangePassword(context.Background(), account.ID, "", "new-secret"); !errors.Is(err, domain.ErrInvalidPassword) {
		t.Fatalf("old empty: %v", err)
	}
	if err := svc.ChangePassword(context.Background(), account.ID, "old-secret", ""); !errors.Is(err, domain.ErrInvalidPassword) {
		t.Fatalf("new empty: %v", err)
	}
}

func activeUser() user.User {
	return user.User{
		ID:           uuid.MustParse("01900000-0000-7000-8000-000000000002"),
		Username:     "ada",
		PasswordHash: "stored",
		Role:         user.RoleAdmin,
		Status:       user.StatusActive,
	}
}

func newService(t *testing.T, users *fakeUsers, sessions *fakeSessions) *Service {
	t.Helper()
	return newServiceAt(t, users, sessions, time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC))
}

func newServiceAt(t *testing.T, users *fakeUsers, sessions *fakeSessions, now time.Time) *Service {
	t.Helper()
	svc, err := NewService(users, sessions, fakeTx{}, &fakeHasher{stored: "stored", password: "old-secret"}, Policy{
		MaxPasswordLength: 128,
		FailureThreshold:  5,
		LockDuration:      time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	svc.now = func() time.Time { return now }
	return svc
}

type fakeTx struct{}

func (fakeTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (fakeTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeUsers struct{ row user.User }

func (f *fakeUsers) Insert(context.Context, user.User) error { return nil }
func (f *fakeUsers) GetByID(_ context.Context, id uuid.UUID) (user.User, error) {
	if f.row.ID != id {
		return user.User{}, domain.ErrUserNotFound
	}
	return f.row, nil
}
func (f *fakeUsers) GetByUsername(context.Context, string) (user.User, error) {
	return user.User{}, domain.ErrUserNotFound
}
func (f *fakeUsers) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (user.User, error) {
	return f.GetByID(ctx, id)
}
func (f *fakeUsers) Update(_ context.Context, u user.User) error                { f.row = u; return nil }
func (f *fakeUsers) List(context.Context, user.ListFilter) ([]user.User, int, error) { return nil, 0, nil }
func (f *fakeUsers) TouchLastActivity(context.Context, uuid.UUID, time.Time) error    { return nil }
func (f *fakeUsers) TouchLastLogout(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *fakeUsers) SetPresence(context.Context, uuid.UUID, bool, time.Time) error { return nil }

type fakeSessions struct{ revoked []uuid.UUID }

func (f *fakeSessions) Insert(context.Context, refreshtoken.TokenFamily) error { return nil }
func (f *fakeSessions) Get(context.Context, uuid.UUID) (refreshtoken.TokenFamily, error) {
	return refreshtoken.TokenFamily{}, refreshtoken.ErrFamilyNotFound
}
func (f *fakeSessions) IncrementAbuse(context.Context, uuid.UUID) (int, error) { return 0, nil }
func (f *fakeSessions) ResetAbuse(context.Context, uuid.UUID) error            { return nil }
func (f *fakeSessions) ExistsByUserAndSession(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}
func (f *fakeSessions) Revoke(context.Context, uuid.UUID, time.Time, string) error { return nil }
func (f *fakeSessions) RevokeAllByUserID(_ context.Context, userID uuid.UUID, _ time.Time) error {
	f.revoked = append(f.revoked, userID)
	return nil
}
func (f *fakeSessions) RevokeAllForDisabledAccount(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (f *fakeSessions) RevokeByUserAndSession(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}

type fakeHasher struct {
	stored   string
	password string
}

func (h *fakeHasher) Hash(password string) (string, error) { return "hashed:" + password, nil }
func (h *fakeHasher) Compare(hash, password string) (bool, error) {
	if hash == h.stored {
		return password == h.password, nil
	}
	return hash == "hashed:"+password, nil
}

type fakeUserTerminator struct {
	calls  int
	userID uuid.UUID
	err    error
}

func (f *fakeUserTerminator) DisconnectUser(_ context.Context, userID uuid.UUID) error {
	f.calls++
	f.userID = userID
	return f.err
}
