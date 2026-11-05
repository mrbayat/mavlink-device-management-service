package job

import "errors"

var (
	ErrEmptyJobID            = errors.New("job id is required")
	ErrEmptyJobName          = errors.New("job name is required")
	ErrEmptyTarget           = errors.New("job target service and action are required")
	ErrInvalidJobStatus      = errors.New("job status is invalid")
	ErrInvalidScheduleType   = errors.New("schedule type is invalid")
	ErrMissingCronExpression = errors.New("cron schedule requires a cron expression")
	ErrInvalidCronExpression = errors.New("cron expression is invalid")
	ErrMissingRunAt          = errors.New("one-time schedule requires run_at")
	ErrInvalidTimezone       = errors.New("timezone is invalid")
	ErrNegativeMaxRetries    = errors.New("max retries must be non negative")
	ErrNegativeTimeout       = errors.New("timeout seconds must be non negative")
	ErrInvalidExecStatus     = errors.New("execution status is invalid")
	ErrEmptyExecutionID      = errors.New("execution id is required")
)
