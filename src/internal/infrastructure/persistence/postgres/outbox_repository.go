package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain/outbox"
)

// OutboxRepository persists outbox_events on the pool or the current transaction.
type OutboxRepository struct {
	pool *Pool
}

// NewOutboxRepository uses the single existing pool.
func NewOutboxRepository(pool *Pool) *OutboxRepository {
	return &OutboxRepository{pool: pool}
}

// Save inserts one pending event.
func (r *OutboxRepository) Save(ctx context.Context, ev outbox.Event) error {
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
	_, err = r.pool.exec(ctx, sqlOutboxInsert,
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

// ClaimPending locks pending rows with FOR UPDATE SKIP LOCKED.
func (r *OutboxRepository) ClaimPending(ctx context.Context, limit int) ([]outbox.Event, error) {
	if limit < 1 {
		return nil, nil
	}
	rows, err := r.pool.query(ctx, sqlOutboxClaimPending, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (outbox.Event, error) {
		return scanOutbox(row)
	})
}

// ClaimOldestPolicy locks the oldest pending router.policy.published row.
func (r *OutboxRepository) ClaimOldestPolicy(ctx context.Context) (outbox.Event, bool, error) {
	ev, err := scanOutbox(r.pool.queryRow(ctx, sqlOutboxClaimOldestPolicy))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return outbox.Event{}, false, nil
		}
		return outbox.Event{}, false, err
	}
	return ev, true, nil
}

// MarkPublished sets status 2 and published_at in the current transaction.
func (r *OutboxRepository) MarkPublished(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	tag, err := r.pool.exec(ctx, sqlOutboxMarkPublished, ids)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("outbox: no rows published")
	}
	return nil
}

// MarkFailed increments attempts and sets status 3 when max_attempts is reached.
func (r *OutboxRepository) MarkFailed(ctx context.Context, id uuid.UUID, cause string, maxAttempts int) error {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	tag, err := r.pool.exec(ctx, sqlOutboxMarkFailed, id, cause, maxAttempts)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("outbox: no rows failed")
	}
	return nil
}

// MarkRetry increments attempts and last_error but leaves status pending.
func (r *OutboxRepository) MarkRetry(ctx context.Context, id uuid.UUID, cause string) error {
	tag, err := r.pool.exec(ctx, sqlOutboxMarkRetry, id, cause)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("outbox: no rows retried")
	}
	return nil
}

func scanOutbox(row rowScanner) (outbox.Event, error) {
	var ev outbox.Event
	var payload []byte
	if err := row.Scan(
		&ev.ID, &ev.AggregateType, &ev.AggregateID, &ev.EventType, &ev.PartitionKey,
		&payload, &ev.Status, &ev.Attempts, &ev.LastError, &ev.CreatedAt, &ev.PublishedAt,
	); err != nil {
		return outbox.Event{}, err
	}
	if err := json.Unmarshal(payload, &ev.Envelope); err != nil {
		return outbox.Event{}, fmt.Errorf("outbox payload: %w", err)
	}
	ev.CreatedAt = ev.CreatedAt.UTC()
	if ev.PublishedAt != nil {
		u := ev.PublishedAt.UTC()
		ev.PublishedAt = &u
	}
	return ev, nil
}
