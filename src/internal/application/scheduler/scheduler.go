package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/job"
	"mavlink-device-management-service/internal/domain/port"
)

// Config tunes the polling loop.
type Config struct {
	PollInterval      time.Duration
	BatchSize         int
	MaxConcurrentJobs int
}

func (c Config) validate() error {
	if c.PollInterval <= 0 {
		return fmt.Errorf("scheduler poll interval must be positive")
	}
	if c.BatchSize <= 0 {
		return fmt.Errorf("scheduler batch size must be positive")
	}
	if c.MaxConcurrentJobs <= 0 {
		return fmt.Errorf("scheduler max concurrent jobs must be positive")
	}
	return nil
}

// Scheduler claims due jobs and hands them to the executor.
type Scheduler struct {
	tx         port.Tx
	jobs       port.JobRepository
	executions port.ExecutionRepository
	planner    port.SchedulePlanner
	executor   *Executor
	cfg        Config

	now   func() time.Time
	slots chan struct{}
	wg    sync.WaitGroup
}

func New(
	tx port.Tx,
	jobs port.JobRepository,
	executions port.ExecutionRepository,
	planner port.SchedulePlanner,
	executor *Executor,
	cfg Config,
) (*Scheduler, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &Scheduler{
		tx:         tx,
		jobs:       jobs,
		executions: executions,
		planner:    planner,
		executor:   executor,
		cfg:        cfg,
		now:        func() time.Time { return time.Now().UTC() },
		slots:      make(chan struct{}, cfg.MaxConcurrentJobs),
	}, nil
}

// Run blocks until ctx is cancelled, then waits for in-flight executions.
func (s *Scheduler) Run(ctx context.Context) error {
	slog.InfoContext(ctx, "scheduler started",
		"poll_interval", s.cfg.PollInterval,
		"batch_size", s.cfg.BatchSize,
		"max_concurrent_jobs", s.cfg.MaxConcurrentJobs,
	)

	if err := s.planUnscheduled(ctx); err != nil {
		slog.ErrorContext(ctx, "failed to plan unscheduled jobs", "err", err)
	}

	ticker := time.NewTicker(s.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.InfoContext(ctx, "scheduler stopping, waiting for in-flight executions")
			s.wg.Wait()
			slog.InfoContext(ctx, "scheduler stopped")
			return nil

		case <-ticker.C:
			if err := s.tick(ctx); err != nil {
				slog.ErrorContext(ctx, "scheduler poll failed", "err", err)
			}
		}
	}
}

func (s *Scheduler) tick(ctx context.Context) error {
	if err := s.planUnscheduled(ctx); err != nil {
		slog.ErrorContext(ctx, "failed to plan unscheduled jobs", "err", err)
	}

	claims, err := s.ClaimDue(ctx)
	if err != nil {
		return err
	}
	if len(claims) == 0 {
		return nil
	}

	slog.InfoContext(ctx, "claimed due jobs", "count", len(claims))
	for _, c := range claims {
		s.dispatch(ctx, c)
	}
	return nil
}

// ClaimDue wins a set of due jobs in a single transaction.
func (s *Scheduler) ClaimDue(ctx context.Context) ([]Claim, error) {
	now := s.now()
	var claims []Claim

	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		claims = nil

		due, err := s.jobs.ClaimDue(ctx, now, s.cfg.BatchSize)
		if err != nil {
			return err
		}

		for _, j := range due {
			scheduledAt := now
			if j.NextRunAt != nil {
				scheduledAt = *j.NextRunAt
			}

			next, hasNext, err := s.planner.Next(j.Schedule, now)
			if err != nil {
				slog.ErrorContext(ctx, "job has an unusable schedule, disabling it",
					"job_id", j.ID.String(),
					"job_name", j.Name,
					"err", err,
				)
				if err := s.jobs.Reschedule(ctx, j.ID, nil, nil, job.StatusDisabled); err != nil {
					return err
				}
				continue
			}

			status := job.StatusActive
			var nextRunAt *time.Time
			if hasNext {
				nextRunAt = &next
			} else {
				status = job.StatusCompleted
			}

			executionID := uuid.Must(uuid.NewV7())
			if err := s.executions.Create(ctx, job.NewExecution(executionID, j.ID, scheduledAt)); err != nil {
				return err
			}
			if err := s.jobs.Reschedule(ctx, j.ID, nextRunAt, &now, status); err != nil {
				return err
			}

			claims = append(claims, Claim{Job: j, ExecutionID: executionID, ScheduledAt: scheduledAt})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}

func (s *Scheduler) planUnscheduled(ctx context.Context) error {
	now := s.now()
	for {
		var fetched int
		err := s.tx.WithTx(ctx, func(ctx context.Context) error {
			jobs, err := s.jobs.ListUnscheduled(ctx, s.cfg.BatchSize)
			if err != nil {
				return err
			}
			fetched = len(jobs)

			for _, j := range jobs {
				next, hasNext, err := s.planner.Next(j.Schedule, now)
				if err != nil {
					slog.ErrorContext(ctx, "job has an unusable schedule, disabling it",
						"job_id", j.ID.String(),
						"job_name", j.Name,
						"err", err,
					)
					if err := s.jobs.Reschedule(ctx, j.ID, nil, nil, job.StatusDisabled); err != nil {
						return err
					}
					continue
				}
				if !hasNext {
					if err := s.jobs.Reschedule(ctx, j.ID, nil, nil, job.StatusCompleted); err != nil {
						return err
					}
					continue
				}

				if err := s.jobs.Reschedule(ctx, j.ID, &next, nil, job.StatusActive); err != nil {
					return err
				}
				slog.InfoContext(ctx, "planned first run for job",
					"job_id", j.ID.String(),
					"job_name", j.Name,
					"next_run_at", next,
				)
			}
			return nil
		})
		if err != nil {
			return err
		}
		if fetched == 0 || fetched < s.cfg.BatchSize {
			return nil
		}
	}
}

func (s *Scheduler) dispatch(ctx context.Context, c Claim) {
	select {
	case s.slots <- struct{}{}:
	case <-ctx.Done():
		s.executor.record(ctx, c, port.ExecutionOutcome{
			Status:       job.ExecutionStatusSkipped,
			ErrorCode:    job.ErrorCodeShutdown,
			ErrorMessage: "worker shut down before the job started",
		})
		return
	}

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer func() { <-s.slots }()
		s.executor.Execute(ctx, c)
	}()
}
