package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/job"
)

// JobRepository reads and reschedules job definitions.
type JobRepository interface {
	ClaimDue(ctx context.Context, now time.Time, limit int) ([]job.Job, error)
	ListUnscheduled(ctx context.Context, limit int) ([]job.Job, error)
	Reschedule(ctx context.Context, id uuid.UUID, nextRunAt, lastRunAt *time.Time, status job.Status) error
}

// ExecutionOutcome is the terminal state of an execution.
type ExecutionOutcome struct {
	Status       job.ExecutionStatus
	FinishedAt   time.Time
	ErrorCode    string
	ErrorMessage string
	Result       []byte
}

// ExecutionRepository persists the per-tick execution ledger.
type ExecutionRepository interface {
	Create(ctx context.Context, e job.Execution) error
	MarkRunning(ctx context.Context, id uuid.UUID, startedAt time.Time, attemptCount int) error
	Complete(ctx context.Context, id uuid.UUID, outcome ExecutionOutcome) error
}

// SchedulePlanner computes the next fire time for a schedule.
type SchedulePlanner interface {
	Next(s job.Schedule, after time.Time) (time.Time, bool, error)
}

// Lock is a best-effort distributed mutex that stops overlapping runs of one job.
type Lock interface {
	Acquire(ctx context.Context, key, owner string, ttl time.Duration) (bool, error)
	Release(ctx context.Context, key, owner string) error
}
