package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/outbox"
)

// Tx runs one function inside a single pool transaction.
type Tx interface {
	WithTx(ctx context.Context, fn func(context.Context) error) error
	WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error
}

// OutboxRepository stores and claims outbox rows on the current executor.
type OutboxRepository interface {
	Save(ctx context.Context, ev outbox.Event) error
	ClaimPending(ctx context.Context, limit int) ([]outbox.Event, error)
	ClaimOldestPolicy(ctx context.Context) (outbox.Event, bool, error)
	MarkPublished(ctx context.Context, ids []uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, cause string, maxAttempts int) error
	MarkRetry(ctx context.Context, id uuid.UUID, cause string) error
}
