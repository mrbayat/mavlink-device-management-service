package realtime

import (
	"context"

	"github.com/google/uuid"
)

// Presence tracks authenticated operator socket liveness (Redis + DB touch).
// Implementations must be best-effort and must not panic.
type Presence interface {
	OnSocketConnected(ctx context.Context, userID uuid.UUID)
	OnSocketDisconnected(ctx context.Context, userID uuid.UUID)
	OnSocketHeartbeat(ctx context.Context, userID uuid.UUID)
}
