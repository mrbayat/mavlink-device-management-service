package job

// Status is the lifecycle state of a job definition.
type Status string

const (
	StatusActive    Status = "ACTIVE"
	StatusPaused    Status = "PAUSED"
	StatusCompleted Status = "COMPLETED"
	StatusDisabled  Status = "DISABLED"
)

func (s Status) Valid() bool {
	switch s {
	case StatusActive, StatusPaused, StatusCompleted, StatusDisabled:
		return true
	}
	return false
}

func (s Status) String() string { return string(s) }

func ParseStatus(v string) (Status, error) {
	s := Status(v)
	if !s.Valid() {
		return "", ErrInvalidJobStatus
	}
	return s, nil
}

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

func (s ExecutionStatus) Terminal() bool {
	switch s {
	case ExecutionStatusSucceeded,
		ExecutionStatusFailed,
		ExecutionStatusTimedOut,
		ExecutionStatusSkipped:
		return true
	}
	return false
}

func ParseExecutionStatus(v string) (ExecutionStatus, error) {
	s := ExecutionStatus(v)
	if !s.Valid() {
		return "", ErrInvalidExecStatus
	}
	return s, nil
}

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
