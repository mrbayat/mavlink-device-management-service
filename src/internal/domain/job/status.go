package job

// Status is the lifecycle state of a job definition.
type Status string

const (
	StatusActive    Status = "ACTIVE"
	StatusPaused    Status = "PAUSED"
	StatusCompleted Status = "COMPLETED"
	StatusDisabled  Status = "DISABLED"
)

func (s Status) String() string { return string(s) }

// ExecutionStatus is the outcome state of a single execution.
// DISPATCHED is intentionally omitted: Management runs runners in-process.
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "PENDING"
	ExecutionStatusRunning   ExecutionStatus = "RUNNING"
	ExecutionStatusSucceeded ExecutionStatus = "SUCCEEDED"
	ExecutionStatusFailed    ExecutionStatus = "FAILED"
	ExecutionStatusTimedOut  ExecutionStatus = "TIMED_OUT"
	ExecutionStatusSkipped   ExecutionStatus = "SKIPPED"
)

func (s ExecutionStatus) Valid() bool {
	switch s {
	case ExecutionStatusPending,
		ExecutionStatusRunning,
		ExecutionStatusSucceeded,
		ExecutionStatusFailed,
		ExecutionStatusTimedOut,
		ExecutionStatusSkipped:
		return true
	}
	return false
}

func (s ExecutionStatus) String() string { return string(s) }

const (
	ErrorCodeRunnerNotRegistered = "RUNNER_NOT_REGISTERED"
	ErrorCodeRunnerError         = "RUNNER_ERROR"
	ErrorCodeRunnerPanic         = "RUNNER_PANIC"
	ErrorCodeTimeout             = "TIMEOUT"
	ErrorCodeShutdown            = "SHUTDOWN"
	ErrorCodeLockUnavailable     = "LOCK_UNAVAILABLE"
	ErrorCodeOverlap             = "OVERLAPPING_RUN"
	ErrorCodeMarkRunning         = "MARK_RUNNING_FAILED"
)
