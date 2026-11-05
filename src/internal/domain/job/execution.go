package job

import (
	"time"

	"github.com/google/uuid"
)

const MaxErrorMessage = 4000

// Execution is the ledger entry for one claimed due moment of a job.
type Execution struct {
	ID           uuid.UUID
	JobID        uuid.UUID
	ScheduledAt  time.Time
	StartedAt    *time.Time
	FinishedAt   *time.Time
	Status       ExecutionStatus
	AttemptCount int
	ErrorCode    string
	ErrorMessage string
	Result       []byte
	CreatedAt    time.Time
}

func NewExecution(id, jobID uuid.UUID, scheduledAt time.Time) Execution {
	return Execution{
		ID:           id,
		JobID:        jobID,
		ScheduledAt:  scheduledAt.UTC(),
		Status:       ExecutionStatusPending,
		AttemptCount: 0,
	}
}

func (e Execution) Validate() error {
	if e.ID == uuid.Nil {
		return ErrEmptyExecutionID
	}
	if e.JobID == uuid.Nil {
		return ErrEmptyJobID
	}
	if !e.Status.Valid() {
		return ErrInvalidExecStatus
	}
	return nil
}

func TruncateErrorMessage(s string) string {
	if len(s) <= MaxErrorMessage {
		return s
	}
	return s[:MaxErrorMessage] + "…(truncated)"
}
