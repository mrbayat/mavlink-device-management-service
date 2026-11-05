package scheduler

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/job"
	"mavlink-device-management-service/internal/domain/port"
)

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memExecRepo struct {
	mu              sync.Mutex
	running         map[uuid.UUID]bool
	complete        map[uuid.UUID]port.ExecutionOutcome
	failMarkRunning bool
}

func newMemExecRepo() *memExecRepo {
	return &memExecRepo{
		running:  make(map[uuid.UUID]bool),
		complete: make(map[uuid.UUID]port.ExecutionOutcome),
	}
}

func (r *memExecRepo) Create(context.Context, job.Execution) error { return nil }

func (r *memExecRepo) MarkRunning(_ context.Context, id uuid.UUID, _ time.Time, _ int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failMarkRunning {
		return errors.New("mark running failed")
	}
	r.running[id] = true
	return nil
}

func (r *memExecRepo) Complete(_ context.Context, id uuid.UUID, outcome port.ExecutionOutcome) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.complete[id] = outcome
	return nil
}

type memLock struct {
	mu       sync.Mutex
	held     map[string]string
	failNext bool
}

func newMemLock() *memLock { return &memLock{held: make(map[string]string)} }

func (l *memLock) Acquire(_ context.Context, key, owner string, _ time.Duration) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failNext {
		l.failNext = false
		return false, errors.New("redis down")
	}
	if _, ok := l.held[key]; ok {
		return false, nil
	}
	l.held[key] = owner
	return true, nil
}

func (l *memLock) Release(_ context.Context, key, owner string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held[key] == owner {
		delete(l.held, key)
	}
	return nil
}

func sampleJob(timeoutSec int) job.Job {
	return job.Job{
		ID:             uuid.Must(uuid.NewV7()),
		Name:           "test-job",
		Target:         job.Target{Service: "mavlink-device-management-service", Action: "log"},
		Status:         job.StatusActive,
		TimeoutSeconds: timeoutSec,
		Schedule: job.Schedule{
			Type:           job.ScheduleTypeCron,
			CronExpression: "@hourly",
			Timezone:       "UTC",
		},
	}
}

func newTestExecutor(lock port.Lock, registry *Registry, execs *memExecRepo) *Executor {
	return NewExecutor(memTx{}, execs, lock, registry, "test-instance", 30*time.Second)
}

func TestExecutor_Success(t *testing.T) {
	t.Parallel()
	execs := newMemExecRepo()
	reg := NewRegistry()
	_ = reg.Register(job.Target{Service: "mavlink-device-management-service", Action: "log"},
		RunnerFunc(func(context.Context, job.Invocation) ([]byte, error) {
			return []byte(`{"ok":true}`), nil
		}))
	ex := newTestExecutor(newMemLock(), reg, execs)
	j := sampleJob(5)
	id := uuid.Must(uuid.NewV7())
	ex.Execute(context.Background(), Claim{Job: j, ExecutionID: id, ScheduledAt: time.Now().UTC()})

	got, ok := execs.complete[id]
	if !ok {
		t.Fatal("expected complete")
	}
	if got.Status != job.ExecutionStatusSucceeded {
		t.Fatalf("status=%s", got.Status)
	}
	if string(got.Result) != `{"ok":true}` {
		t.Fatalf("result=%s", got.Result)
	}
}

func TestExecutor_RunnerError(t *testing.T) {
	t.Parallel()
	execs := newMemExecRepo()
	reg := NewRegistry()
	_ = reg.Register(job.Target{Service: "mavlink-device-management-service", Action: "log"},
		RunnerFunc(func(context.Context, job.Invocation) ([]byte, error) {
			return nil, errors.New("boom")
		}))
	ex := newTestExecutor(newMemLock(), reg, execs)
	j := sampleJob(5)
	id := uuid.Must(uuid.NewV7())
	ex.Execute(context.Background(), Claim{Job: j, ExecutionID: id, ScheduledAt: time.Now().UTC()})

	got := execs.complete[id]
	if got.Status != job.ExecutionStatusFailed || got.ErrorCode != job.ErrorCodeRunnerError {
		t.Fatalf("got %#v", got)
	}
}

func TestExecutor_OverlapSkipped(t *testing.T) {
	t.Parallel()
	execs := newMemExecRepo()
	lock := newMemLock()
	j := sampleJob(5)
	_, _ = lock.Acquire(context.Background(), j.ID.String(), "other", time.Minute)

	reg := NewRegistry()
	_ = reg.Register(j.Target, RunnerFunc(func(context.Context, job.Invocation) ([]byte, error) {
		t.Fatal("runner must not run")
		return nil, nil
	}))
	ex := newTestExecutor(lock, reg, execs)
	id := uuid.Must(uuid.NewV7())
	ex.Execute(context.Background(), Claim{Job: j, ExecutionID: id, ScheduledAt: time.Now().UTC()})

	got := execs.complete[id]
	if got.Status != job.ExecutionStatusSkipped || got.ErrorCode != job.ErrorCodeOverlap {
		t.Fatalf("got %#v", got)
	}
}

func TestExecutor_Timeout(t *testing.T) {
	t.Parallel()
	execs := newMemExecRepo()
	reg := NewRegistry()
	_ = reg.Register(job.Target{Service: "mavlink-device-management-service", Action: "log"},
		RunnerFunc(func(ctx context.Context, _ job.Invocation) ([]byte, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}))
	ex := newTestExecutor(newMemLock(), reg, execs)
	j := sampleJob(1)
	id := uuid.Must(uuid.NewV7())
	ex.Execute(context.Background(), Claim{Job: j, ExecutionID: id, ScheduledAt: time.Now().UTC()})

	got := execs.complete[id]
	if got.Status != job.ExecutionStatusTimedOut || got.ErrorCode != job.ErrorCodeTimeout {
		t.Fatalf("got %#v", got)
	}
}

func TestExecutor_RunnerNotRegistered(t *testing.T) {
	t.Parallel()
	execs := newMemExecRepo()
	ex := newTestExecutor(newMemLock(), NewRegistry(), execs)
	j := sampleJob(5)
	id := uuid.Must(uuid.NewV7())
	ex.Execute(context.Background(), Claim{Job: j, ExecutionID: id, ScheduledAt: time.Now().UTC()})

	got := execs.complete[id]
	if got.Status != job.ExecutionStatusFailed || got.ErrorCode != job.ErrorCodeRunnerNotRegistered {
		t.Fatalf("got %#v", got)
	}
}

func TestExecutor_MarkRunningFailedRecordsOutcome(t *testing.T) {
	t.Parallel()
	execs := newMemExecRepo()
	execs.failMarkRunning = true
	reg := NewRegistry()
	_ = reg.Register(job.Target{Service: "mavlink-device-management-service", Action: "log"},
		RunnerFunc(func(context.Context, job.Invocation) ([]byte, error) {
			t.Fatal("runner must not run")
			return nil, nil
		}))
	ex := newTestExecutor(newMemLock(), reg, execs)
	j := sampleJob(5)
	id := uuid.Must(uuid.NewV7())
	ex.Execute(context.Background(), Claim{Job: j, ExecutionID: id, ScheduledAt: time.Now().UTC()})

	got, ok := execs.complete[id]
	if !ok {
		t.Fatal("expected recorded outcome")
	}
	if got.Status != job.ExecutionStatusFailed || got.ErrorCode != job.ErrorCodeMarkRunning {
		t.Fatalf("got %#v", got)
	}
}

func TestRegistry_DuplicateRegister(t *testing.T) {
	t.Parallel()
	reg := NewRegistry()
	target := job.Target{Service: "svc", Action: "act"}
	fn := RunnerFunc(func(context.Context, job.Invocation) ([]byte, error) { return nil, nil })
	if err := reg.Register(target, fn); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(target, fn); err == nil {
		t.Fatal("expected duplicate error")
	}
}
