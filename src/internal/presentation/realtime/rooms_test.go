package realtime

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestSessionAndUserRoomNames(t *testing.T) {
	t.Parallel()
	sessionID := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	userID := uuid.MustParse("01900000-0000-7000-8000-000000000002")
	if got := SessionRoom(sessionID); got != "session:01900000-0000-7000-8000-0000000000bb" {
		t.Fatalf("SessionRoom=%q", got)
	}
	if got := UserRoom(userID); got != "user:01900000-0000-7000-8000-000000000002" {
		t.Fatalf("UserRoom=%q", got)
	}
	if got := DevicePresenceRoom(); got != "device_presence" {
		t.Fatalf("DevicePresenceRoom=%q", got)
	}
}

func TestSessionEndedJSON(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(SessionEnded{Reason: SessionEndedReasonLogout})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"reason":"logout"}` {
		t.Fatalf("json=%s", raw)
	}
	if EventSessionEnded != "session_ended" {
		t.Fatalf("event=%q", EventSessionEnded)
	}
}

func TestDisconnectNilServerSafe(t *testing.T) {
	t.Parallel()
	var s *Server
	ctx := context.Background()
	if err := s.DisconnectSession(ctx, uuid.MustParse("01900000-0000-7000-8000-000000000002"), uuid.MustParse("01900000-0000-7000-8000-0000000000bb")); err != nil {
		t.Fatal(err)
	}
	if err := s.DisconnectUser(ctx, uuid.MustParse("01900000-0000-7000-8000-000000000002")); err != nil {
		t.Fatal(err)
	}
}
