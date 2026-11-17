package createuser

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/user"
)

var actorID = uuid.MustParse("01900000-0000-7000-8000-00000000000a")

func TestCreate_AdminCreatesAdmin(t *testing.T) {
	users := &fakeUsers{}
	svc := newService(t, users)
	got, err := svc.Create(context.Background(), actorID, user.RoleAdmin, "  Ada  ", "secret-pass", "Ada Lovelace", user.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != user.StatusActive {
		t.Fatalf("status = %s", got.Status)
	}
	if got.Username != "ada" {
		t.Fatalf("username = %q", got.Username)
	}
	if got.Fullname != "Ada Lovelace" {
		t.Fatalf("fullname = %q", got.Fullname)
	}
	if got.Role != user.RoleAdmin {
		t.Fatalf("role = %s", got.Role)
	}
	if got.CreatedBy != actorID || got.UpdatedBy != actorID {
		t.Fatalf("actors: %+v", got)
	}
	if got.PasswordHash != "hashed:secret-pass" {
		t.Fatalf("hash = %q", got.PasswordHash)
	}
	if users.inserted == nil || users.inserted.ID != got.ID {
		t.Fatal("insert was not called")
	}
}

func TestCreate_AdminCannotCreateSuperadmin(t *testing.T) {
	users := &fakeUsers{}
	svc := newService(t, users)
	_, err := svc.Create(context.Background(), actorID, user.RoleAdmin, "ada", "secret-pass", "Ada Lovelace", user.RoleSuperadmin)
	if !errors.Is(err, ErrCannotCreateSuperadmin) {
		t.Fatalf("err = %v", err)
	}
	if users.inserted != nil {
		t.Fatal("insert was called")
	}
}

func TestCreate_SuperadminCreatesSuperadmin(t *testing.T) {
	users := &fakeUsers{}
	svc := newService(t, users)
	got, err := svc.Create(context.Background(), actorID, user.RoleSuperadmin, "root", "secret-pass", "Root Operator", user.RoleSuperadmin)
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != user.RoleSuperadmin || got.Status != user.StatusActive {
		t.Fatalf("got = %+v", got)
	}
	if users.inserted == nil {
		t.Fatal("insert was not called")
	}
}

func TestCreate_UsernameConflict(t *testing.T) {
	svc := newService(t, &fakeUsers{conflict: true})
	_, err := svc.Create(context.Background(), actorID, user.RoleAdmin, "ada", "secret-pass", "Ada Lovelace", user.RoleAdmin)
	if !errors.Is(err, domain.ErrUsernameConflict) {
		t.Fatalf("err = %v", err)
	}
}

func TestCreate_AdminCreatesOperator(t *testing.T) {
	users := &fakeUsers{}
	svc := newService(t, users)
	got, err := svc.Create(context.Background(), actorID, user.RoleAdmin, "ops", "secret-pass", "Ops User", user.RoleOperator)
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != user.RoleOperator {
		t.Fatalf("role=%s", got.Role)
	}
}

func TestCreate_InvalidFields(t *testing.T) {
	svc := newService(t, &fakeUsers{})
	cases := []struct {
		name     string
		actor    uuid.UUID
		username string
		password string
		fullname string
		role     user.Role
		want     error
	}{
		{"actor", uuid.Nil, "ada", "secret-pass", "Ada", user.RoleAdmin, domain.ErrInvalidUserID},
		{"password_empty", actorID, "ada", "", "Ada", user.RoleAdmin, domain.ErrInvalidPassword},
		{"password_long", actorID, "ada", strings.Repeat("x", 129), "Ada", user.RoleAdmin, domain.ErrInvalidPassword},
		{"username", actorID, "---", "secret-pass", "Ada", user.RoleAdmin, domain.ErrInvalidUsername},
		{"fullname", actorID, "ada", "secret-pass", "  ", user.RoleAdmin, domain.ErrInvalidFullname},
		{"role", actorID, "ada", "secret-pass", "Ada", "VIEWER", domain.ErrInvalidUserRole},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tc.actor, user.RoleAdmin, tc.username, tc.password, tc.fullname, tc.role)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v want %v", err, tc.want)
			}
		})
	}
}

func newService(t *testing.T, users *fakeUsers) *Service {
	t.Helper()
	svc, err := NewService(users, fakeHasher{}, Policy{MaxPasswordLength: 128})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

type fakeUsers struct {
	inserted *user.User
	conflict bool
}

func (f *fakeUsers) Insert(_ context.Context, u user.User) error {
	if f.conflict {
		return domain.ErrUsernameConflict
	}
	copied := u
	f.inserted = &copied
	return nil
}
func (f *fakeUsers) GetByID(context.Context, uuid.UUID) (user.User, error) {
	return user.User{}, domain.ErrUserNotFound
}
func (f *fakeUsers) GetByUsername(context.Context, string) (user.User, error) {
	return user.User{}, domain.ErrUserNotFound
}
func (f *fakeUsers) GetByIDForUpdate(context.Context, uuid.UUID) (user.User, error) {
	return user.User{}, domain.ErrUserNotFound
}
func (f *fakeUsers) Update(context.Context, user.User) error { return nil }
func (f *fakeUsers) List(context.Context, user.ListFilter) ([]user.User, int, error) {
	return nil, 0, nil
}
func (f *fakeUsers) TouchLastActivity(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *fakeUsers) TouchLastLogout(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *fakeUsers) SetPresence(context.Context, uuid.UUID, bool, time.Time) error { return nil }

type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) { return "hashed:" + password, nil }
func (fakeHasher) Compare(string, string) (bool, error) { return false, nil }
