package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/connection"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

func TestFromConnectionListItem_PresenceWire(t *testing.T) {
	now := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	session := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	reason := "stale"
	item := connection.ListItem{
		ID:               uuid.MustParse("01900000-0000-7000-8000-0000000000c1"),
		DroneID:          uuid.MustParse("01900000-0000-7000-8000-0000000000b1"),
		DMLinkID:         uuid.MustParse("01900000-0000-7000-8000-0000000000b2"),
		GCSControllerID:  uuid.MustParse("01900000-0000-7000-8000-0000000000b3"),
		Status:           connection.StatusActive,
		PresenceStatus:   connection.PresenceStatusPartial,
		CreatedAt:        now,
		UpdatedAt:        now,
		DMLinkPresence: &dompresence.EndpointStatus{
			Online: true, CurrentSessionID: &session, UpdatedAt: now,
		},
		GCSControllerPresence: &dompresence.EndpointStatus{
			Online: false, LastDisconnectedAt: &now, LastDisconnectReason: &reason, UpdatedAt: now,
		},
	}
	raw, err := json.Marshal(FromConnectionListItem(item))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["presence_status"] != "partial" {
		t.Fatalf("presence_status=%v", got["presence_status"])
	}
	dm, ok := got["dm_link_presence"].(map[string]any)
	if !ok || dm["online"] != true {
		t.Fatalf("dm_link_presence=%v", got["dm_link_presence"])
	}
	gcs, ok := got["gcs_controller_presence"].(map[string]any)
	if !ok || gcs["online"] != false {
		t.Fatalf("gcs_controller_presence=%v", got["gcs_controller_presence"])
	}
	if _, ok := got["presence"]; ok {
		t.Fatalf("unexpected single presence field: %s", raw)
	}
}

func TestFromConnectionListItem_NilPresenceObjects(t *testing.T) {
	item := connection.ListItem{
		ID:              uuid.Must(uuid.NewV7()),
		DroneID:         uuid.Must(uuid.NewV7()),
		DMLinkID:        uuid.Must(uuid.NewV7()),
		GCSControllerID: uuid.Must(uuid.NewV7()),
		Status:          connection.StatusActive,
		PresenceStatus:  connection.PresenceStatusOffline,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}
	got := FromConnectionListItem(item)
	if got.DMLinkPresence == nil || got.DMLinkPresence.Online {
		t.Fatalf("dm=%+v", got.DMLinkPresence)
	}
	if got.GCSControllerPresence == nil || got.GCSControllerPresence.Online {
		t.Fatalf("gcs=%+v", got.GCSControllerPresence)
	}
	if got.PresenceStatus != "offline" {
		t.Fatalf("presence_status=%q", got.PresenceStatus)
	}
}
