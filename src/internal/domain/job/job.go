package job

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

const DefaultTimeout = 5 * time.Minute

// Target names the service and action that own the work.
type Target struct {
	Service string
	Action  string
}

func (t Target) Key() string { return t.Service + ":" + t.Action }

func (t Target) IsZero() bool {
	return strings.TrimSpace(t.Service) == "" || strings.TrimSpace(t.Action) == ""
}

// Job is a scheduled job definition.
type Job struct {
	ID             uuid.UUID
	Name           string
	Description    string
	Target         Target
	Schedule       Schedule
	Status         Status
	NextRunAt      *time.Time
	LastRunAt      *time.Time
	MaxRetries     int
	TimeoutSeconds int
	Payload        []byte
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (j Job) Timeout() time.Duration {
	if j.TimeoutSeconds <= 0 {
		return DefaultTimeout
	}
	return time.Duration(j.TimeoutSeconds) * time.Second
}
