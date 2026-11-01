package outbox

import (
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/policy"
)

const (
	StatusPending int16 = 1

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

// FromPolicy builds a router policy event. partition_key is the decimal revision.
func FromPolicy(version int, pub policy.Publication, actor uuid.UUID) (Event, error) {
	ev, err := New(AggregateRouterPolicy, pub.ID, PolicyPublished, version, pub.PublishedAt, actor, pub.Message)
	if err != nil {
		return Event{}, err
	}
	ev.PartitionKey = strconv.FormatInt(pub.Revision, 10)
	return ev, nil
}
