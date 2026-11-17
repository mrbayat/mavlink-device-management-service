package user_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/user"
)

var actor = uuid.MustParse("01900000-0000-7000-8000-000000000001")

func TestNew_RejectsInvalid(t *testing.T) {
	t.Parallel()
	hash := "argon2id-hash"
	cases := []struct {
		name     string
		username string
		hash     string
		fullname string
		role     user.Role
		created  uuid.UUID
		want     error
	}{
		{"username_empty", "  ", hash, "Ada", user.RoleAdmin, actor, domain.ErrInvalidUsername},
		{"username_long", strings.Repeat("a", 65), hash, "Ada", user.RoleAdmin, actor, domain.ErrInvalidUsername},
		{"username_symbols", "---", hash, "Ada", user.RoleAdmin, actor, domain.ErrInvalidUsername},
		{"fullname_empty", "ada", hash, "  ", user.RoleAdmin, actor, domain.ErrInvalidFullname},
		{"fullname_long", "ada", hash, strings.Repeat("n", 129), user.RoleAdmin, actor, domain.ErrInvalidFullname},
		{"fullname_control", "ada", hash, "bad\nname", user.RoleAdmin, actor, domain.ErrInvalidFullname},
		{"hash_empty", "ada", "  ", "Ada", user.RoleAdmin, actor, domain.ErrInvalidPasswordHash},
		{"role", "ada", hash, "Ada", "admin", actor, domain.ErrInvalidUserRole},
		{"created_by", "ada", hash, "Ada", user.RoleAdmin, uuid.Nil, domain.ErrInvalidCreatedBy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := user.New(tc.username, tc.hash, tc.fullname, tc.role, tc.created)
			if err != tc.want {
				t.Fatalf("got %v want %v", err, tc.want)
			}
			if !domain.IsValidation(err) {
				t.Fatalf("want validation: %v", err)
			}
		})
	}
}

func TestNew_NormalizesUsername(t *testing.T) {
	t.Parallel()
	got, err := user.New("  Ada.Ops  ", "hash", " Ada Lovelace ", user.RoleSuperadmin, actor)
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != "ada.ops" {
		t.Fatalf("username = %q", got.Username)
	}
	if got.Fullname != "Ada Lovelace" {
		t.Fatalf("fullname = %q", got.Fullname)
	}
	if got.ID == uuid.Nil || got.ID.Version() != 7 {
		t.Fatalf("id version: %v", got.ID)
	}
	if got.Role != user.RoleSuperadmin || got.Status != user.StatusActive {
		t.Fatalf("role/status: %+v", got)
	}
	if got.CreatedBy != actor || got.UpdatedBy != actor {
		t.Fatalf("actors: %+v", got)
	}
	if !got.CreatedAt.Equal(got.UpdatedAt) || got.CreatedAt.Location() != time.UTC {
		t.Fatalf("timestamps: %+v", got)
	}
	if got.Online {
		t.Fatal("new user must default online=false")
	}
	if got.LastActivityAt != nil {
		t.Fatal("new user must default last_activity_at=nil")
	}
}

func TestNormalizeUsername(t *testing.T) {
	t.Parallel()
	got, err := user.NormalizeUsername("  Admin  ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "admin" {
		t.Fatalf("got %q", got)
	}
}

func TestDeactivateActivate(t *testing.T) {
	t.Parallel()
	u, err := user.New("ada", "hash", "Ada", user.RoleAdmin, actor)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 10, 27, 12, 0, 0, 0, time.UTC)
	other := uuid.MustParse("01900000-0000-7000-8000-000000000002")

	if err := u.Activate(other, now); err != domain.ErrUserAlreadyActive {
		t.Fatalf("activate active: %v", err)
	}
	if err := u.Deactivate(other, now); err != nil {
		t.Fatal(err)
	}
	if u.Status != user.StatusInactive || u.UpdatedBy != other || !u.UpdatedAt.Equal(now) {
		t.Fatalf("after deactivate: %+v", u)
	}
	if err := u.Deactivate(actor, now); err != domain.ErrUserAlreadyInactive {
		t.Fatalf("deactivate again: %v", err)
	}
	later := now.Add(time.Minute)
	if err := u.Activate(actor, later); err != nil {
		t.Fatal(err)
	}
	if u.Status != user.StatusActive || u.UpdatedBy != actor || !u.UpdatedAt.Equal(later) {
		t.Fatalf("after activate: %+v", u)
	}
	if err := u.Activate(actor, later); err != domain.ErrUserAlreadyActive {
		t.Fatalf("activate again: %v", err)
	}
}

func TestLoginLock(t *testing.T) {
	t.Parallel()
	u, err := user.New("ada", "hash", "Ada", user.RoleAdmin, actor)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	if u.IsLocked(now) {
		t.Fatal("fresh user is locked")
	}
	u.RegisterLoginFailure(now, user.DefaultFailureThreshold, user.DefaultLockDuration)
	if u.FailedAttempts != 1 || u.LockedUntil != nil {
		t.Fatalf("under threshold: %+v", u)
	}
	for i := 0; i < user.DefaultFailureThreshold-1; i++ {
		u.RegisterLoginFailure(now, user.DefaultFailureThreshold, user.DefaultLockDuration)
	}
	if !u.IsLocked(now) || u.FailedAttempts != user.DefaultFailureThreshold {
		t.Fatalf("at threshold: %+v", u)
	}
	if !u.LockedUntil.Equal(now.Add(user.DefaultLockDuration)) {
		t.Fatalf("until = %v", u.LockedUntil)
	}
	if u.IsLocked(now.Add(user.DefaultLockDuration)) {
		t.Fatal("lock has elapsed at the until instant")
	}
	u.RegisterLoginSuccess()
	if u.FailedAttempts != 0 || u.LockedUntil != nil || u.IsLocked(now) {
		t.Fatalf("after success: %+v", u)
	}
}

func TestRecordLogin(t *testing.T) {
	t.Parallel()
	u, err := user.New("ada", "hash", "Ada", user.RoleAdmin, actor)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	until := now.Add(time.Minute)
	u.FailedAttempts = 3
	u.LockedUntil = &until
	u.RecordLogin(now)
	if u.FailedAttempts != 0 || u.LockedUntil != nil {
		t.Fatalf("lockout: %+v", u)
	}
	if u.LastLogin == nil || !u.LastLogin.Equal(now) {
		t.Fatalf("last_login=%v", u.LastLogin)
	}
}

func TestSetPasswordHash(t *testing.T) {
	t.Parallel()
	u, err := user.New("ada", "old-hash", "Ada", user.RoleAdmin, actor)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	until := now.Add(time.Minute)
	u.FailedAttempts = 4
	u.LockedUntil = &until
	other := uuid.MustParse("01900000-0000-7000-8000-000000000002")
	if err := u.SetPasswordHash("  new-hash  ", other, now); err != nil {
		t.Fatal(err)
	}
	if u.PasswordHash != "new-hash" || u.UpdatedBy != other || !u.UpdatedAt.Equal(now) {
		t.Fatalf("after set: %+v", u)
	}
	if u.FailedAttempts != 0 || u.LockedUntil != nil {
		t.Fatalf("lockout: %+v", u)
	}
	if err := u.SetPasswordHash("  ", other, now); err != domain.ErrInvalidPasswordHash {
		t.Fatalf("empty hash: %v", err)
	}
}

func TestIsValidation_ExcludesLifecycle(t *testing.T) {
	t.Parallel()
	if domain.IsValidation(domain.ErrUserNotFound) || domain.IsValidation(domain.ErrUsernameConflict) ||
		domain.IsValidation(domain.ErrUserAlreadyInactive) || domain.IsValidation(domain.ErrUserAlreadyActive) {
		t.Fatal("lifecycle errors must not be validation")
	}
}
