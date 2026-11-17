package listusers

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

func TestList_NewestFirst(t *testing.T) {
	older := sampleUser("01900000-0000-7000-8000-0000000000aa", "ada", user.RoleAdmin, user.StatusActive, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	newer := sampleUser("01900000-0000-7000-8000-0000000000bb", "root", user.RoleSuperadmin, user.StatusActive, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	svc := newService(t, &fakeUsers{rows: []user.User{newer, older}})
	got, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Username != "root" || got[1].Username != "ada" {
		t.Fatalf("got = %+v", usernames(got))
	}
}

func TestList_RoleAndStatusExact(t *testing.T) {
	admin := sampleUser("01900000-0000-7000-8000-0000000000aa", "ada", user.RoleAdmin, user.StatusActive, time.Now().UTC())
	super := sampleUser("01900000-0000-7000-8000-0000000000bb", "root", user.RoleSuperadmin, user.StatusActive, time.Now().UTC())
	inactive := sampleUser("01900000-0000-7000-8000-0000000000cc", "old", user.RoleAdmin, user.StatusInactive, time.Now().UTC())
	fake := &fakeUsers{rows: []user.User{admin, super, inactive}}
	svc := newService(t, fake)
	_, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20, Role: "ADMIN", Status: "ACTIVE"})
	if err != nil {
		t.Fatal(err)
	}
	if fake.last.Role != user.RoleAdmin || fake.last.Status != user.StatusActive {
		t.Fatalf("filter = %+v", fake.last)
	}
}

func TestList_AdminSeesSuperadmin(t *testing.T) {
	admin := sampleUser("01900000-0000-7000-8000-0000000000aa", "ada", user.RoleAdmin, user.StatusActive, time.Now().UTC())
	super := sampleUser("01900000-0000-7000-8000-0000000000bb", "root", user.RoleSuperadmin, user.StatusActive, time.Now().UTC())
	fake := &fakeUsers{rows: []user.User{admin, super}}
	svc := newService(t, fake)
	got, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if fake.last.Role != "" {
		t.Fatalf("hidden role filter = %q", fake.last.Role)
	}
	if len(got) != 2 {
		t.Fatalf("got = %+v", usernames(got))
	}
}

func TestList_UsernameLowercasedContains(t *testing.T) {
	rows := []user.User{sampleUser("01900000-0000-7000-8000-0000000000aa", "ada.ops", user.RoleAdmin, user.StatusActive, time.Now().UTC())}
	fake := &fakeUsers{rows: rows}
	svc := newService(t, fake)
	got, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20, Username: "  Ada  "})
	if err != nil {
		t.Fatal(err)
	}
	if fake.last.Username != "ada" {
		t.Fatalf("filter username = %q", fake.last.Username)
	}
	if len(got) != 1 {
		t.Fatalf("got = %+v", usernames(got))
	}
}

func TestList_InvalidFilters(t *testing.T) {
	svc := newService(t, &fakeUsers{})
	cases := []struct {
		name string
		in   ListInput
		want error
	}{
		{"role", ListInput{Page: 1, Limit: 20, Role: "OPERATOR"}, domain.ErrInvalidUserRole},
		{"status", ListInput{Page: 1, Limit: 20, Status: "LOCKED"}, domain.ErrInvalidStatus},
		{"username_long", ListInput{Page: 1, Limit: 20, Username: strings.Repeat("a", 65)}, domain.ErrInvalidUsername},
		{"fullname_long", ListInput{Page: 1, Limit: 20, Fullname: strings.Repeat("n", 129)}, domain.ErrInvalidFullname},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := svc.List(context.Background(), tc.in)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v want %v", err, tc.want)
			}
		})
	}
}

func TestList_Empty(t *testing.T) {
	svc := newService(t, &fakeUsers{})
	got, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("nil slice")
	}
	if len(got) != 0 {
		t.Fatalf("got = %+v", got)
	}
}

func TestList_OnlineFromEntity(t *testing.T) {
	u := sampleUser("01900000-0000-7000-8000-0000000000aa", "ada", user.RoleAdmin, user.StatusActive, time.Now().UTC())
	u.Online = true
	svc := newService(t, &fakeUsers{rows: []user.User{u}})
	got, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Online {
		t.Fatalf("got=%+v", got)
	}
}

func TestList_OnlineFilter(t *testing.T) {
	fake := &fakeUsers{}
	svc := newService(t, fake)
	want := true
	_, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20, Online: &want})
	if err != nil {
		t.Fatal(err)
	}
	if fake.last.Online == nil || !*fake.last.Online {
		t.Fatalf("filter online = %v", fake.last.Online)
	}
	_, _, err = svc.List(context.Background(), ListInput{Page: 1, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if fake.last.Online != nil {
		t.Fatalf("empty online filter = %v", fake.last.Online)
	}
}

func newService(t *testing.T, users *fakeUsers) *Service {
	t.Helper()
	svc, err := NewService(users)
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func sampleUser(id, name string, role user.Role, status user.Status, created time.Time) user.User {
	return user.User{
		ID:           uuid.MustParse(id),
		Username:     name,
		PasswordHash: "hashed-secret",
		Fullname:     name + " User",
		Role:         role,
		Status:       status,
		CreatedAt:    created,
	}
}

func usernames(items []user.User) []string {
	out := make([]string, 0, len(items))
	for _, u := range items {
		out = append(out, u.Username)
	}
	return out
}

type fakeUsers struct {
	rows []user.User
	last user.ListFilter
}

func (f *fakeUsers) Insert(context.Context, user.User) error { return nil }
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
func (f *fakeUsers) List(_ context.Context, filter user.ListFilter) ([]user.User, int, error) {
	f.last = filter
	out := make([]user.User, 0, len(f.rows))
	return append(out, f.rows...), len(f.rows), nil
}
func (f *fakeUsers) TouchLastActivity(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *fakeUsers) TouchLastLogout(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *fakeUsers) SetPresence(context.Context, uuid.UUID, bool, time.Time) error { return nil }
