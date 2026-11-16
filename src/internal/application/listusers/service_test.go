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
	got, online, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Username != "root" || got[1].Username != "ada" {
		t.Fatalf("got = %+v", usernames(got))
	}
	if online[got[0].ID] || online[got[1].ID] {
		t.Fatalf("expected offline without OnlineSource, got %#v", online)
	}
}

func TestList_RoleAndStatusExact(t *testing.T) {
	admin := sampleUser("01900000-0000-7000-8000-0000000000aa", "ada", user.RoleAdmin, user.StatusActive, time.Now().UTC())
	super := sampleUser("01900000-0000-7000-8000-0000000000bb", "root", user.RoleSuperadmin, user.StatusActive, time.Now().UTC())
	inactive := sampleUser("01900000-0000-7000-8000-0000000000cc", "old", user.RoleAdmin, user.StatusInactive, time.Now().UTC())
	fake := &fakeUsers{rows: []user.User{admin, super, inactive}}
	svc := newService(t, fake)
	_, _, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20, Role: "ADMIN", Status: "ACTIVE"})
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
	got, _, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20})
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
	got, _, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20, Username: "  Ada  "})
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
			_, _, _, err := svc.List(context.Background(), tc.in)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v want %v", err, tc.want)
			}
		})
	}
}

func TestList_Empty(t *testing.T) {
	svc := newService(t, &fakeUsers{})
	got, online, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("nil slice")
	}
	if len(got) != 0 {
		t.Fatalf("got = %+v", got)
	}
	if len(online) != 0 {
		t.Fatalf("online = %#v", online)
	}
}

func TestList_OnlineFromSource(t *testing.T) {
	u := sampleUser("01900000-0000-7000-8000-0000000000aa", "ada", user.RoleAdmin, user.StatusActive, time.Now().UTC())
	svc := newServiceWithOnline(t, &fakeUsers{rows: []user.User{u}}, &fakeOnline{
		flags: map[uuid.UUID]bool{u.ID: true},
	})
	_, online, _, err := svc.List(context.Background(), ListInput{Page: 1, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if !online[u.ID] {
		t.Fatalf("online=%v", online)
	}
}

func newService(t *testing.T, users *fakeUsers) *Service {
	t.Helper()
	return newServiceWithOnline(t, users, nil)
}

func newServiceWithOnline(t *testing.T, users *fakeUsers, online OnlineSource) *Service {
	t.Helper()
	svc, err := NewService(users, online)
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

type fakeOnline struct {
	flags map[uuid.UUID]bool
	err   error
}

func (f *fakeOnline) AreOnline(_ context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make(map[uuid.UUID]bool, len(userIDs))
	for _, id := range userIDs {
		out[id] = f.flags[id]
	}
	return out, nil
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
