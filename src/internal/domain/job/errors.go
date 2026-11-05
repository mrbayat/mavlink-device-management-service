package job

import "errors"

var (
	ErrEmptyJobID            = errors.New("job id is required")
	ErrInvalidScheduleType   = errors.New("schedule type is invalid")
	ErrMissingCronExpression = errors.New("cron schedule requires a cron expression")
	ErrInvalidCronExpression = errors.New("cron expression is invalid")
	ErrMissingRunAt          = errors.New("one-time schedule requires run_at")
	ErrInvalidTimezone       = errors.New("timezone is invalid")
	ErrInvalidExecStatus     = errors.New("execution status is invalid")
	ErrEmptyExecutionID      = errors.New("execution id is required")
)
