package job

import (
	"time"

	"github.com/google/uuid"
)

// Invocation identifies one runner call.
type Invocation struct {
	Job           Job
	ExecutionID   uuid.UUID
	AttemptNumber int
	ScheduledAt   time.Time
}
