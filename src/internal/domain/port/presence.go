package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/presence"
)

// PresenceEventInbox records seen Kafka presence event ids for idempotency.
type PresenceEventInbox interface {
	// TryInsert returns true when eventID was newly recorded, false when already seen.
	TryInsert(ctx context.Context, eventID uuid.UUID, receivedAt time.Time) (inserted bool, err error)
}

// PresenceConnectionRepository stores durable presence intervals.
type PresenceConnectionRepository interface {
	Create(ctx context.Context, row presence.Connection) error
	GetBySessionID(ctx context.Context, sessionID uuid.UUID) (presence.Connection, error)
	GetOpenByEndpoint(ctx context.Context, endpointType string, endpointID uuid.UUID) (presence.Connection, error)
	// Close sets disconnect fields. disconnectedEventID may be uuid.Nil for reconcile closes.
	Close(ctx context.Context, sessionID uuid.UUID, disconnectedAt time.Time, reason string, disconnectedEventID uuid.UUID) error
}
