package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/user"
)

func TestFromUser_NullLastActivityAndOffline(t *testing.T) {
	t.Parallel()
	u := user.User{
		ID:        uuid.MustParse("01900000-0000-7000-8000-0000000000aa"),
		Username:  "ada",
		Fullname:  "Ada",
		Role:      user.RoleAdmin,
		Status:    user.StatusActive,
		CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
	raw, err := json.Marshal(FromUser(u))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"01900000-0000-7000-8000-0000000000aa","username":"ada","fullname":"Ada","role":"ADMIN","status":"ACTIVE","created_at":"2026-01-02T03:04:05Z","online":false,"last_activity_at":null}`
	if string(raw) != want {
		t.Fatalf("got %s", raw)
	}
}

func TestFromUsers_OnlineAndLastActivity(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 16, 8, 0, 0, 0, time.UTC)
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	u := user.User{
		ID:             id,
		Username:       "root",
		Fullname:       "Root",
		Role:           user.RoleSuperadmin,
		Status:         user.StatusActive,
		CreatedAt:      time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		LastActivityAt: &at,
	}
	items := FromUsers([]user.User{u}, map[uuid.UUID]bool{id: true})
	raw, err := json.Marshal(items[0])
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"01900000-0000-7000-8000-0000000000bb","username":"root","fullname":"Root","role":"SUPERADMIN","status":"ACTIVE","created_at":"2026-06-01T00:00:00Z","online":true,"last_activity_at":"2026-11-16T08:00:00Z"}`
	if string(raw) != want {
		t.Fatalf("got %s", raw)
	}
}
