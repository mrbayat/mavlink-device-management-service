package presence

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

const (
	EventConnected    = "endpoint.connected"
	EventDisconnected = "endpoint.disconnected"

	TypeDMLink        = "dm_link"
	TypeGCSController = "gcs_controller"

	ReasonDetach         = "detach"
	ReasonSuperseded     = "superseded"
	ReasonRouterShutdown = "router_shutdown"
	ReasonReconciled     = "reconciled"
	ReasonStale          = "stale"
)

// Event is one router presence edge payload from Kafka.
type Event struct {
	EventID          string `json:"event_id"`
	EventType        string `json:"event_type"`
	SessionID        string `json:"session_id"`
	RouterInstanceID string `json:"router_instance_id"`
	EndpointType     string `json:"endpoint_type"`
	EndpointID       string `json:"endpoint_id"`
	At               string `json:"at"`
	Reason           string `json:"reason,omitempty"`
}

// Parsed is a validated presence event with typed fields.
type Parsed struct {
	EventID          uuid.UUID
	EventType        string
	SessionID        uuid.UUID
	RouterInstanceID uuid.UUID
	EndpointType     string
	EndpointID       uuid.UUID
	At               time.Time
	Reason           string
}

// Connection is one durable presence interval row.
type Connection struct {
	SessionID           uuid.UUID
	EndpointType        string
	EndpointID          uuid.UUID
	RouterInstanceID    uuid.UUID
	ConnectedAt         time.Time
	DisconnectedAt      *time.Time
	DisconnectReason    *string
	ConnectedEventID    uuid.UUID
	DisconnectedEventID *uuid.UUID
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// ParseEvent unmarshals and validates a Kafka presence value.
// Unknown event_type returns (nil, domain.ErrPresenceEventUnknown) so the consumer can skip+ack.
func ParseEvent(raw []byte) (Parsed, error) {
	var ev Event
	if err := json.Unmarshal(raw, &ev); err != nil {
		return Parsed{}, domain.ErrPresenceEventInvalid
	}
	eventType := strings.TrimSpace(ev.EventType)
	switch eventType {
	case EventConnected, EventDisconnected:
	default:
		return Parsed{}, domain.ErrPresenceEventUnknown
	}

	eventID, err := parseUUID(ev.EventID)
	if err != nil {
		return Parsed{}, domain.ErrPresenceEventInvalid
	}
	sessionID, err := parseUUID(ev.SessionID)
	if err != nil {
		return Parsed{}, domain.ErrPresenceEventInvalid
	}
	routerID, err := parseUUID(ev.RouterInstanceID)
	if err != nil {
		return Parsed{}, domain.ErrPresenceEventInvalid
	}
	endpointID, err := parseUUID(ev.EndpointID)
	if err != nil {
		return Parsed{}, domain.ErrPresenceEventInvalid
	}
	endpointType := strings.TrimSpace(ev.EndpointType)
	if endpointType != TypeDMLink && endpointType != TypeGCSController {
		return Parsed{}, domain.ErrPresenceEventInvalid
	}
	at, err := time.Parse(time.RFC3339, strings.TrimSpace(ev.At))
	if err != nil {
		return Parsed{}, domain.ErrPresenceEventInvalid
	}
	at = at.UTC()

	reason := strings.TrimSpace(ev.Reason)
	if eventType == EventDisconnected {
		switch reason {
		case ReasonDetach, ReasonSuperseded, ReasonRouterShutdown:
		default:
			return Parsed{}, domain.ErrPresenceEventInvalid
		}
	} else if reason != "" {
		return Parsed{}, domain.ErrPresenceEventInvalid
	}

	return Parsed{
		EventID:          eventID,
		EventType:        eventType,
		SessionID:        sessionID,
		RouterInstanceID: routerID,
		EndpointType:     endpointType,
		EndpointID:       endpointID,
		At:               at,
		Reason:           reason,
	}, nil
}

func parseUUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, domain.ErrPresenceEventInvalid
	}
	return id, nil
}
