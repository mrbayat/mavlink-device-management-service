package job_execution

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	domjob "mavlink-device-management-service/internal/domain/job"
	"mavlink-device-management-service/internal/domain/port"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
)

// Repository persists the per-tick execution ledger.
type Repository struct {
	pool *pg.Pool
}

func NewRepository(pool *pg.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, e domjob.Execution) error {
	if err := e.Validate(); err != nil {
		return fmt.Errorf("job_executions insert: %w", err)
	}
	_, err := r.pool.Exec(ctx, sqlExecutionInsert,
		e.ID,
		e.JobID,
		e.ScheduledAt.UTC(),
		e.Status.String(),
		e.AttemptCount,
	)
	if err != nil {
		return fmt.Errorf("job_executions insert %s: %w", e.ID, err)
	}
	return nil
}

func (r *Repository) MarkRunning(ctx context.Context, id uuid.UUID, startedAt time.Time, attemptCount int) error {
	_, err := r.pool.Exec(ctx, sqlExecutionMarkRunning,
		id,
		domjob.ExecutionStatusRunning.String(),
		startedAt.UTC(),
		attemptCount,
	)
	if err != nil {
		return fmt.Errorf("job_executions mark running %s: %w", id, err)
	}
	return nil
}

func (r *Repository) Complete(ctx context.Context, id uuid.UUID, outcome port.ExecutionOutcome) error {
	_, err := r.pool.Exec(ctx, sqlExecutionComplete,
		id,
		outcome.Status.String(),
		outcome.FinishedAt.UTC(),
		outcome.ErrorCode,
		outcome.ErrorMessage,
		outcome.Result,
	)
	if err != nil {
		return fmt.Errorf("job_executions complete %s: %w", id, err)
	}
	return nil
}
