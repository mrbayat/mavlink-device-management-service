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
	// ListOpenOlderThan returns open rows with connected_at at or before olderThan, oldest first.
	ListOpenOlderThan(ctx context.Context, olderThan time.Time, limit int) ([]presence.Connection, error)
	// Close sets disconnect fields. disconnectedEventID may be uuid.Nil for reconcile/stale closes.
	Close(ctx context.Context, sessionID uuid.UUID, disconnectedAt time.Time, reason string, disconnectedEventID uuid.UUID) error
}

// PresenceRouterLiveness reports whether a router instance heartbeat key is alive in Redis.
type PresenceRouterLiveness interface {
	// Alive is true when the configured router presence Redis key exists. Redis errors must be returned, not treated as dead.
	Alive(ctx context.Context, routerInstanceID uuid.UUID) (bool, error)
}

// PresenceEndpointStatusRepository upserts the latest known status per endpoint.
type PresenceEndpointStatusRepository interface {
	// MarkOnline promotes the endpoint to online with the given session (always wins).
	MarkOnline(ctx context.Context, endpointType string, endpointID, sessionID, routerInstanceID uuid.UUID, connectedAt time.Time) error
	// MarkOfflineIfSession sets offline only when current_session_id matches sessionID (or no row yet).
	// routerInstanceID is stored on insert; on update the existing router_instance_id is kept.
	// applied is false when the update was a no-op (session mismatch / already offline).
	MarkOfflineIfSession(ctx context.Context, endpointType string, endpointID, sessionID, routerInstanceID uuid.UUID, disconnectedAt time.Time, reason string) (applied bool, err error)
}
