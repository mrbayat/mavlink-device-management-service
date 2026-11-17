package setpassword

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
	actorID  = uuid.MustParse("01900000-0000-7000-8000-00000000000a")
	targetID = uuid.MustParse("01900000-0000-7000-8000-00000000000b")
)

func TestSetPassword_CannotSetOwn(t *testing.T) {
	svc := newService(t, &fakeUsers{row: adminUser(actorID)}, &fakeSessions{})
	err := svc.SetPassword(context.Background(), actorID, user.RoleSuperadmin, actorID, "new-secret")
	if !errors.Is(err, ErrCannotSetOwnPassword) {
		t.Fatalf("err = %v", err)
	}
}

func TestSetPassword_AdminCannotSetSuperadmin(t *testing.T) {
	target := adminUser(targetID)
	target.Role = user.RoleSuperadmin
	svc := newService(t, &fakeUsers{row: target}, &fakeSessions{})
	err := svc.SetPassword(context.Background(), actorID, user.RoleAdmin, targetID, "new-secret")
	if !errors.Is(err, ErrCannotSetSuperadminPassword) {
		t.Fatalf("err = %v", err)
	}
}

func TestSetPassword_SuperadminSetsAdmin(t *testing.T) {
	target := adminUser(targetID)
	until := time.Date(2026, 10, 28, 13, 0, 0, 0, time.UTC)
	target.FailedAttempts = 4
	target.LockedUntil = &until
	users := &fakeUsers{row: target}
	sessions := &fakeSessions{}
	svc := newService(t, users, sessions)
	if err := svc.SetPassword(context.Background(), actorID, user.RoleSuperadmin, targetID, "new-secret"); err != nil {
		t.Fatal(err)
	}
	if users.row.PasswordHash != "hashed:new-secret" {
		t.Fatalf("hash = %q", users.row.PasswordHash)
	}
	if users.row.UpdatedBy != actorID {
		t.Fatalf("updated_by = %s", users.row.UpdatedBy)
	}
	if users.row.FailedAttempts != 0 || users.row.LockedUntil != nil {
		t.Fatalf("lockout: %+v", users.row)
	}
	if len(sessions.revoked) != 1 || sessions.revoked[0] != targetID {
		t.Fatalf("revoked = %v", sessions.revoked)
	}
}

func TestSetPassword_SuperadminSetsOtherSuperadmin(t *testing.T) {
	target := adminUser(targetID)
	target.Role = user.RoleSuperadmin
	users := &fakeUsers{row: target}
	svc := newService(t, users, &fakeSessions{})
	if err := svc.SetPassword(context.Background(), actorID, user.RoleSuperadmin, targetID, "new-secret"); err != nil {
		t.Fatal(err)
	}
	if users.row.PasswordHash != "hashed:new-secret" {
		t.Fatalf("hash = %q", users.row.PasswordHash)
	}
}

func TestSetPassword_InactiveTargetStillSet(t *testing.T) {
	target := adminUser(targetID)
	target.Status = user.StatusInactive
	users := &fakeUsers{row: target}
	svc := newService(t, users, &fakeSessions{})
	if err := svc.SetPassword(context.Background(), actorID, user.RoleSuperadmin, targetID, "new-secret"); err != nil {
		t.Fatal(err)
	}
	if users.row.PasswordHash != "hashed:new-secret" {
		t.Fatalf("hash = %q", users.row.PasswordHash)
	}
}

func TestSetPassword_NotFound(t *testing.T) {
	svc := newService(t, &fakeUsers{}, &fakeSessions{})
	err := svc.SetPassword(context.Background(), actorID, user.RoleSuperadmin, targetID, "new-secret")
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestSetPassword_InvalidTarget(t *testing.T) {
	svc := newService(t, &fakeUsers{}, &fakeSessions{})
	err := svc.SetPassword(context.Background(), actorID, user.RoleAdmin, uuid.Nil, "new-secret")
	if !errors.Is(err, domain.ErrInvalidUserID) {
		t.Fatalf("err = %v", err)
	}
}

func adminUser(id uuid.UUID) user.User {
	return user.User{
		ID:           id,
		Username:     "ada",
		PasswordHash: "stored",
		Role:         user.RoleAdmin,
		Status:       user.StatusActive,
	}
}

func newService(t *testing.T, users *fakeUsers, sessions *fakeSessions) *Service {
	t.Helper()
	svc, err := NewService(users, sessions, fakeTx{}, &fakeHasher{}, Policy{MaxPasswordLength: 128})
	if err != nil {
		t.Fatal(err)
	}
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

type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) { return "hashed:" + password, nil }
func (fakeHasher) Compare(string, string) (bool, error) { return false, nil }
