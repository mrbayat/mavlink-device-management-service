package userstatus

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

func TestDeactivate_CannotChangeOwn(t *testing.T) {
	svc := newService(t, &fakeUsers{row: adminUser(actorID)}, &fakeSessions{})
	wantErr(t, svc.Deactivate(context.Background(), actorID, user.RoleSuperadmin, actorID), ErrCannotChangeOwnStatus)
}

func TestDeactivate_AdminCannotChangeSuperadmin(t *testing.T) {
	svc := newService(t, &fakeUsers{row: withRole(adminUser(targetID), user.RoleSuperadmin)}, &fakeSessions{})
	wantErr(t, svc.Deactivate(context.Background(), actorID, user.RoleAdmin, targetID), ErrCannotChangeSuperadminStatus)
}

func TestDeactivate_SuccessRevokesAccountDisabled(t *testing.T) {
	users := &fakeUsers{row: adminUser(targetID)}
	sessions := &fakeSessions{}
	svc := newService(t, users, sessions)
	if err := svc.Deactivate(context.Background(), actorID, user.RoleSuperadmin, targetID); err != nil {
		t.Fatal(err)
	}
	if users.row.Status != user.StatusInactive {
		t.Fatalf("status = %s", users.row.Status)
	}
	if users.row.UpdatedBy != actorID {
		t.Fatalf("updated_by = %s", users.row.UpdatedBy)
	}
	if len(sessions.revoked) != 1 || sessions.revoked[0] != targetID {
		t.Fatalf("revoked = %v", sessions.revoked)
	}
	if len(sessions.reasons) != 1 || sessions.reasons[0] != refreshtoken.RevokeReasonAccountDisabled {
		t.Fatalf("reasons = %v", sessions.reasons)
	}
}

func TestDeactivate_SuperadminChangesOtherSuperadmin(t *testing.T) {
	users := &fakeUsers{row: withRole(adminUser(targetID), user.RoleSuperadmin)}
	svc := newService(t, users, &fakeSessions{})
	if err := svc.Deactivate(context.Background(), actorID, user.RoleSuperadmin, targetID); err != nil {
		t.Fatal(err)
	}
	if users.row.Status != user.StatusInactive {
		t.Fatalf("status = %s", users.row.Status)
	}
}

func TestDeactivate_AlreadyInactive(t *testing.T) {
	sessions := &fakeSessions{}
	svc := newService(t, &fakeUsers{row: withStatus(adminUser(targetID), user.StatusInactive)}, sessions)
	wantErr(t, svc.Deactivate(context.Background(), actorID, user.RoleSuperadmin, targetID), domain.ErrUserAlreadyInactive)
	if len(sessions.revoked) != 0 {
		t.Fatalf("revoked = %v", sessions.revoked)
	}
}

func TestDeactivate_NotFound(t *testing.T) {
	svc := newService(t, &fakeUsers{}, &fakeSessions{})
	wantErr(t, svc.Deactivate(context.Background(), actorID, user.RoleSuperadmin, targetID), domain.ErrUserNotFound)
}

func TestActivate_CannotChangeOwn(t *testing.T) {
	svc := newService(t, &fakeUsers{row: withStatus(adminUser(actorID), user.StatusInactive)}, &fakeSessions{})
	wantErr(t, svc.Activate(context.Background(), actorID, user.RoleSuperadmin, actorID), ErrCannotChangeOwnStatus)
}

func TestActivate_AdminCannotChangeSuperadmin(t *testing.T) {
	target := withRole(adminUser(targetID), user.RoleSuperadmin)
	target.Status = user.StatusInactive
	svc := newService(t, &fakeUsers{row: target}, &fakeSessions{})
	wantErr(t, svc.Activate(context.Background(), actorID, user.RoleAdmin, targetID), ErrCannotChangeSuperadminStatus)
}

func TestActivate_SuccessDoesNotRevoke(t *testing.T) {
	users := &fakeUsers{row: withStatus(adminUser(targetID), user.StatusInactive)}
	sessions := &fakeSessions{}
	svc := newService(t, users, sessions)
	if err := svc.Activate(context.Background(), actorID, user.RoleSuperadmin, targetID); err != nil {
		t.Fatal(err)
	}
	if users.row.Status != user.StatusActive {
		t.Fatalf("status = %s", users.row.Status)
	}
	if users.row.UpdatedBy != actorID {
		t.Fatalf("updated_by = %s", users.row.UpdatedBy)
	}
	if len(sessions.revoked) != 0 {
		t.Fatalf("activate revoked sessions: %v", sessions.revoked)
	}
}

func TestActivate_AlreadyActive(t *testing.T) {
	svc := newService(t, &fakeUsers{row: adminUser(targetID)}, &fakeSessions{})
	wantErr(t, svc.Activate(context.Background(), actorID, user.RoleSuperadmin, targetID), domain.ErrUserAlreadyActive)
}

func TestActivate_AfterDeactivateDoesNotRevokeAgain(t *testing.T) {
	users := &fakeUsers{row: adminUser(targetID)}
	sessions := &fakeSessions{}
	svc := newService(t, users, sessions)
	if err := svc.Deactivate(context.Background(), actorID, user.RoleSuperadmin, targetID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Activate(context.Background(), actorID, user.RoleSuperadmin, targetID); err != nil {
		t.Fatal(err)
	}
	if users.row.Status != user.StatusActive {
		t.Fatalf("status = %s", users.row.Status)
	}
	if len(sessions.revoked) != 1 || sessions.reasons[0] != refreshtoken.RevokeReasonAccountDisabled {
		t.Fatalf("revoked=%v reasons=%v", sessions.revoked, sessions.reasons)
	}
}

func TestDeactivate_InvalidTarget(t *testing.T) {
	svc := newService(t, &fakeUsers{}, &fakeSessions{})
	wantErr(t, svc.Deactivate(context.Background(), actorID, user.RoleAdmin, uuid.Nil), domain.ErrInvalidUserID)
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

func withRole(u user.User, role user.Role) user.User {
	u.Role = role
	return u
}

func withStatus(u user.User, status user.Status) user.User {
	u.Status = status
	return u
}

func wantErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v", err)
	}
}

func newService(t *testing.T, users *fakeUsers, sessions *fakeSessions) *Service {
	t.Helper()
	svc, err := NewService(users, sessions, fakeTx{})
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

type fakeSessions struct {
	revoked []uuid.UUID
	reasons []string
}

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
	f.reasons = append(f.reasons, refreshtoken.RevokeReasonLogoutAll)
	return nil
}
func (f *fakeSessions) RevokeAllForDisabledAccount(_ context.Context, userID uuid.UUID, _ time.Time) error {
	f.revoked = append(f.revoked, userID)
	f.reasons = append(f.reasons, refreshtoken.RevokeReasonAccountDisabled)
	return nil
}
func (f *fakeSessions) RevokeByUserAndSession(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}
