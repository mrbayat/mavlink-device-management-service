package outbox

import (
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/policy"
)

const (
	StatusPending   int16 = 1
	StatusPublished int16 = 2
	StatusFailed    int16 = 3

	AggregateIdentity = "identity"
	AggregateGrant    = "grant"

	IdentityCreated        = "identity.created"
	IdentityDeactivated    = "identity.deactivated"
	IdentityActivated      = "identity.activated"
	IdentityFingerprintSet = "identity.fingerprint_set"
	IdentityDeleted        = "identity.deleted"
	GrantCreated           = "grant.created"
	GrantDeactivated       = "grant.deactivated"
	GrantActivated         = "grant.activated"

	AggregateRouterPolicy = policy.AggregateType
	PolicyPublished       = policy.EventPublished
)

// Envelope is the JSON stored in outbox_events.payload.
type Envelope struct {
	EventID       string    `json:"eventId"`
	EventType     string    `json:"eventType"`
	EventVersion  int       `json:"eventVersion"`
	OccurredAt    time.Time `json:"occurredAt"`
	AggregateType string    `json:"aggregateType"`
	AggregateID   string    `json:"aggregateId"`
	ActorID       string    `json:"actorId"`
	Data          any       `json:"data"`
}

// Event is one durable outbox row.
type Event struct {
	ID            uuid.UUID
	AggregateType string
	AggregateID   uuid.UUID
	EventType     string
	PartitionKey  string
	Envelope      Envelope
	Status        int16
	Attempts      int
	LastError     *string
	CreatedAt     time.Time
	PublishedAt   *time.Time
}

// New builds a pending event. eventId equals the row id.
func New(aggregateType string, aggregateID uuid.UUID, eventType string, version int, occurredAt time.Time, actor uuid.UUID, data any) (Event, error) {
	if aggregateType == "" || aggregateID == uuid.Nil || eventType == "" || version < 1 || actor == uuid.Nil {
		return Event{}, fmt.Errorf("outbox: invalid event")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Event{}, err
	}
	if data == nil {
		data = map[string]any{}
	}
	occurredAt = occurredAt.UTC()
	return Event{
		ID:            id,
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		EventType:     eventType,
		PartitionKey:  aggregateID.String(),
		Envelope: Envelope{
			EventID:       id.String(),
			EventType:     eventType,
			EventVersion:  version,
			OccurredAt:    occurredAt,
			AggregateType: aggregateType,
			AggregateID:   aggregateID.String(),
			ActorID:       actor.String(),
			Data:          data,
		},
		Status:    StatusPending,
		CreatedAt: occurredAt,
	}, nil
}

// FromIdentity builds an identity event. data has no PEM or request body.
func FromIdentity(eventType string, version int, id identity.Identity, actor uuid.UUID) (Event, error) {
	var fp any
	if id.Fingerprint != "" {
		fp = id.Fingerprint
	}
	return New(AggregateIdentity, id.ID, eventType, version, id.UpdatedAt, actor, map[string]any{
		"id":           id.ID.String(),
		"role":         string(id.Role),
		"fingerprint":  fp,
		"status":       string(id.Status),
		"display_name": id.DisplayName,
	})
}

// FromGrant builds a grant event. data has no PEM or request body.
func FromGrant(eventType string, version int, g grant.Grant, actor uuid.UUID) (Event, error) {
	return New(AggregateGrant, g.ID, eventType, version, g.UpdatedAt, actor, map[string]any{
		"id":        g.ID.String(),
		"device_id": g.DeviceID.String(),
		"gcs_id":    g.GCSID.String(),
		"mode":      g.Mode,
		"status":    string(g.Status),
	})
}

// FromPolicy builds a router policy event. partition_key is the decimal revision.
func FromPolicy(version int, pub policy.Publication, actor uuid.UUID) (Event, error) {
	ev, err := New(AggregateRouterPolicy, pub.ID, PolicyPublished, version, pub.PublishedAt, actor, pub.Message)
	if err != nil {
		return Event{}, err
	}
	ev.PartitionKey = strconv.FormatInt(pub.Revision, 10)
	return ev, nil
}
