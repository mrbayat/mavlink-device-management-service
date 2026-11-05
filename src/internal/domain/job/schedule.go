package job

import (
	"fmt"
	"strings"
	"time"
)

// ScheduleType selects how the next occurrence of a job is derived.
type ScheduleType string

const (
	ScheduleTypeCron    ScheduleType = "CRON"
	ScheduleTypeOneTime ScheduleType = "ONE_TIME"
)

func (t ScheduleType) Valid() bool {
	switch t {
	case ScheduleTypeCron, ScheduleTypeOneTime:
		return true
	}
	return false
}

func (t ScheduleType) String() string { return string(t) }

// Schedule is the timing definition of a job.
type Schedule struct {
	Type           ScheduleType
	CronExpression string
	RunAt          *time.Time
	Timezone       string
}

func (s Schedule) Validate() error {
	switch s.Type {
	case ScheduleTypeCron:
		if strings.TrimSpace(s.CronExpression) == "" {
			return ErrMissingCronExpression
		}
	case ScheduleTypeOneTime:
		if s.RunAt == nil {
			return ErrMissingRunAt
		}
	default:
		return fmt.Errorf("%w: %q", ErrInvalidScheduleType, s.Type)
	}
	if _, err := s.Location(); err != nil {
		return err
	}
	return nil
}

func (s Schedule) Location() (*time.Location, error) {
	tz := strings.TrimSpace(s.Timezone)
	if tz == "" {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", ErrInvalidTimezone, tz)
	}
	return loc, nil
}
