package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	domoutbox "mavlink-device-management-service/internal/domain/outbox"
)

// OutboxRepository persists outbox_events on the pool or the current transaction.
type OutboxRepository struct {
	pool *pg.Pool
}

// NewOutboxRepository uses the single existing pool.
func NewOutboxRepository(pool *pg.Pool) *OutboxRepository {
	return &OutboxRepository{pool: pool}
}

// Save inserts one pending event.
func (r *OutboxRepository) Save(ctx context.Context, ev domoutbox.Event) error {
	payload, err := json.Marshal(ev.Envelope)
	if err != nil {
		return fmt.Errorf("outbox payload: %w", err)
	}
	var lastErr any
	if ev.LastError != nil {
		lastErr = *ev.LastError
	}
	var publishedAt any
	if ev.PublishedAt != nil {
		publishedAt = ev.PublishedAt.UTC()
	}
	_, err = r.pool.Exec(ctx, sqlOutboxInsert,
		ev.ID,
		ev.AggregateType,
		ev.AggregateID,
		ev.EventType,
		ev.PartitionKey,
		payload,
		ev.Status,
		ev.Attempts,
		lastErr,
		ev.CreatedAt.UTC(),
		publishedAt,
	)
	return err
}

// ClaimOldestPolicy locks the oldest pending router.policy.published row.
func (r *OutboxRepository) ClaimOldestPolicy(ctx context.Context) (domoutbox.Event, bool, error) {
	ev, err := scanOutbox(r.pool.QueryRow(ctx, sqlOutboxClaimOldestPolicy))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domoutbox.Event{}, false, nil
		}
		return domoutbox.Event{}, false, err
	}
	return ev, true, nil
}

// MarkPublished sets status 2 and published_at in the current transaction.
func (r *OutboxRepository) MarkPublished(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	tag, err := r.pool.Exec(ctx, sqlOutboxMarkPublished, ids)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("outbox: no rows published")
	}
	return nil
}

// MarkRetry increments attempts and last_error but leaves status pending.
func (r *OutboxRepository) MarkRetry(ctx context.Context, id uuid.UUID, cause string) error {
	tag, err := r.pool.Exec(ctx, sqlOutboxMarkRetry, id, cause)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("outbox: no rows retried")
	}
	return nil
}

func scanOutbox(row pg.RowScanner) (domoutbox.Event, error) {
	var ev domoutbox.Event
	var payload []byte
	if err := row.Scan(
		&ev.ID, &ev.AggregateType, &ev.AggregateID, &ev.EventType, &ev.PartitionKey,
		&payload, &ev.Status, &ev.Attempts, &ev.LastError, &ev.CreatedAt, &ev.PublishedAt,
	); err != nil {
		return domoutbox.Event{}, err
	}
	if err := json.Unmarshal(payload, &ev.Envelope); err != nil {
		return domoutbox.Event{}, fmt.Errorf("outbox payload: %w", err)
	}
	ev.CreatedAt = ev.CreatedAt.UTC()
	if ev.PublishedAt != nil {
		u := ev.PublishedAt.UTC()
		ev.PublishedAt = &u
	}
	return ev, nil
}
