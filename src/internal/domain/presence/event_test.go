package presence_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/presence"
)

func TestParseEvent_Connected(t *testing.T) {
	t.Parallel()
	eventID := uuid.Must(uuid.NewV7())
	sessionID := uuid.Must(uuid.NewV7())
	routerID := uuid.Must(uuid.NewV7())
	endpointID := uuid.Must(uuid.NewV7())
	raw, err := json.Marshal(map[string]any{
		"event_id":           eventID.String(),
		"event_type":         presence.EventConnected,
		"session_id":         sessionID.String(),
		"router_instance_id": routerID.String(),
		"endpoint_type":      presence.TypeGCSController,
		"endpoint_id":        endpointID.String(),
		"at":                 "2026-11-04T08:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := presence.ParseEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.EventID != eventID || got.SessionID != sessionID || got.EndpointType != presence.TypeGCSController {
		t.Fatalf("%+v", got)
	}
	if !got.At.Equal(time.Date(2026, 11, 4, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("at=%v", got.At)
	}
}

func TestParseEvent_DisconnectedRequiresReason(t *testing.T) {
	t.Parallel()
	raw, _ := json.Marshal(map[string]any{
		"event_id":           uuid.Must(uuid.NewV7()).String(),
		"event_type":         presence.EventDisconnected,
		"session_id":         uuid.Must(uuid.NewV7()).String(),
		"router_instance_id": uuid.Must(uuid.NewV7()).String(),
		"endpoint_type":      presence.TypeDMLink,
		"endpoint_id":        uuid.Must(uuid.NewV7()).String(),
		"at":                 "2026-11-04T08:00:00Z",
	})
	if _, err := presence.ParseEvent(raw); !errors.Is(err, domain.ErrPresenceEventInvalid) {
		t.Fatalf("err=%v", err)
	}
}

func TestParseEvent_UnknownType(t *testing.T) {
	t.Parallel()
	raw, _ := json.Marshal(map[string]any{
		"event_id":           uuid.Must(uuid.NewV7()).String(),
		"event_type":         "endpoint.other",
		"session_id":         uuid.Must(uuid.NewV7()).String(),
		"router_instance_id": uuid.Must(uuid.NewV7()).String(),
		"endpoint_type":      presence.TypeDMLink,
		"endpoint_id":        uuid.Must(uuid.NewV7()).String(),
		"at":                 "2026-11-04T08:00:00Z",
	})
	if _, err := presence.ParseEvent(raw); !errors.Is(err, domain.ErrPresenceEventUnknown) {
		t.Fatalf("err=%v", err)
	}
}
