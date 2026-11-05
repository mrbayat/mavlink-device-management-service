package scheduler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/job"
	"mavlink-device-management-service/internal/domain/port"
)

const (
	recordTimeout = 10 * time.Second
	firstAttempt  = 1
)

// Claim is a job whose tick was won: next_run_at is advanced and the execution row exists.
type Claim struct {
	Job         job.Job
	ExecutionID uuid.UUID
	ScheduledAt time.Time
}

// Executor turns a claim into a run: lock → runner → record.
type Executor struct {
	tx         port.Tx
	executions port.ExecutionRepository
	lock       port.Lock
	registry   *Registry
	instanceID string
	lockGrace  time.Duration
}

func NewExecutor(
	tx port.Tx,
	executions port.ExecutionRepository,
	lock port.Lock,
	registry *Registry,
	instanceID string,
	lockGrace time.Duration,
) *Executor {
	return &Executor{
		tx:         tx,
		executions: executions,
		lock:       lock,
		registry:   registry,
		instanceID: instanceID,
		lockGrace:  lockGrace,
	}
}

// Execute runs one claimed job. Failures are recorded outcomes; it never returns an error.
func (e *Executor) Execute(ctx context.Context, c Claim) {
	j := c.Job
	logAttrs := []any{
		"job_id", j.ID.String(),
		"job_name", j.Name,
		"execution_id", c.ExecutionID.String(),
		"instance_id", e.instanceID,
	}

	owner := e.instanceID + ":" + c.ExecutionID.String()
	lockKey := j.ID.String()
	lockTTL := j.Timeout() + e.lockGrace

	acquired, err := e.lock.Acquire(ctx, lockKey, owner, lockTTL)
	if err != nil {
		slog.ErrorContext(ctx, "job lock unavailable, execution abandoned", append(logAttrs, "err", err)...)
		e.record(ctx, c, port.ExecutionOutcome{
			Status:       job.ExecutionStatusFailed,
			ErrorCode:    job.ErrorCodeLockUnavailable,
			ErrorMessage: err.Error(),
		})
		return
	}
	if !acquired {
		slog.WarnContext(ctx, "job skipped: previous execution still running", logAttrs...)
		e.record(ctx, c, port.ExecutionOutcome{
			Status:       job.ExecutionStatusSkipped,
			ErrorCode:    job.ErrorCodeOverlap,
			ErrorMessage: "another worker is already running this job",
		})
		return
	}
	defer func() {
		if err := e.lock.Release(context.WithoutCancel(ctx), lockKey, owner); err != nil {
			slog.ErrorContext(ctx, "failed to release job lock", append(logAttrs, "err", err)...)
		}
	}()

	runner, ok := e.registry.Lookup(j.Target)
	if !ok {
		err := fmt.Errorf("no runner registered for target %s", j.Target.Key())
		slog.ErrorContext(ctx, "job has no runner", append(logAttrs, "err", err)...)
		e.record(ctx, c, port.ExecutionOutcome{
			Status:       job.ExecutionStatusFailed,
			ErrorCode:    job.ErrorCodeRunnerNotRegistered,
			ErrorMessage: err.Error(),
		})
		return
	}

	startedAt := time.Now().UTC()
	if err := e.begin(ctx, c.ExecutionID, startedAt); err != nil {
		slog.ErrorContext(ctx, "failed to mark job execution as running", append(logAttrs, "err", err)...)
		e.record(ctx, c, port.ExecutionOutcome{
			Status:       job.ExecutionStatusFailed,
			ErrorCode:    job.ErrorCodeMarkRunning,
			ErrorMessage: job.TruncateErrorMessage(err.Error()),
		})
		return
	}

	invocation := job.Invocation{
		Job:           j,
		ExecutionID:   c.ExecutionID,
		AttemptNumber: firstAttempt,
		ScheduledAt:   c.ScheduledAt,
	}

	slog.InfoContext(ctx, "job execution started", append(logAttrs,
		"target", j.Target.Key(),
		"scheduled_at", c.ScheduledAt,
		"timeout", j.Timeout(),
	)...)

	runCtx, cancel := context.WithTimeout(ctx, j.Timeout())
	result, runErr := safeRun(runCtx, runner, invocation)
	cancel()

	outcome := classify(ctx, runErr, result)
	outcome.FinishedAt = time.Now().UTC()
	duration := outcome.FinishedAt.Sub(startedAt)

	e.record(ctx, c, outcome)

	endAttrs := append(logAttrs, "status", outcome.Status.String(), "duration", duration)
	if outcome.Status == job.ExecutionStatusSucceeded {
		slog.InfoContext(ctx, "job execution succeeded", endAttrs...)
		return
	}
	slog.ErrorContext(ctx, "job execution finished unsuccessfully",
		append(endAttrs, "error_code", outcome.ErrorCode, "err", outcome.ErrorMessage)...)
}

func (e *Executor) begin(ctx context.Context, executionID uuid.UUID, startedAt time.Time) error {
	return e.tx.WithTx(ctx, func(ctx context.Context) error {
		return e.executions.MarkRunning(ctx, executionID, startedAt, firstAttempt)
	})
}

func (e *Executor) record(ctx context.Context, c Claim, outcome port.ExecutionOutcome) {
	if outcome.FinishedAt.IsZero() {
		outcome.FinishedAt = time.Now().UTC()
	}

	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	err := e.tx.WithTx(writeCtx, func(ctx context.Context) error {
		return e.executions.Complete(ctx, c.ExecutionID, outcome)
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to record job execution outcome",
			"job_id", c.Job.ID.String(),
			"execution_id", c.ExecutionID.String(),
			"status", outcome.Status.String(),
			"err", err,
		)
	}
}

func safeRun(ctx context.Context, runner Runner, in job.Invocation) (result []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: %v\n%s", errRunnerPanic, r, debug.Stack())
		}
	}()
	return runner.Run(ctx, in)
}

var errRunnerPanic = errors.New("runner panicked")

func classify(parent context.Context, runErr error, result []byte) port.ExecutionOutcome {
	switch {
	case runErr == nil:
		return port.ExecutionOutcome{Status: job.ExecutionStatusSucceeded, Result: result}

	case errors.Is(runErr, errRunnerPanic):
		return port.ExecutionOutcome{
			Status:       job.ExecutionStatusFailed,
			ErrorCode:    job.ErrorCodeRunnerPanic,
			ErrorMessage: job.TruncateErrorMessage(runErr.Error()),
		}

	case parent.Err() != nil:
		return port.ExecutionOutcome{
			Status:       job.ExecutionStatusFailed,
			ErrorCode:    job.ErrorCodeShutdown,
			ErrorMessage: "worker shut down before the job finished",
		}

	case errors.Is(runErr, context.DeadlineExceeded):
		return port.ExecutionOutcome{
			Status:       job.ExecutionStatusTimedOut,
			ErrorCode:    job.ErrorCodeTimeout,
			ErrorMessage: job.TruncateErrorMessage(runErr.Error()),
		}

	default:
		return port.ExecutionOutcome{
			Status:       job.ExecutionStatusFailed,
			ErrorCode:    job.ErrorCodeRunnerError,
			ErrorMessage: job.TruncateErrorMessage(runErr.Error()),
		}
	}
}
