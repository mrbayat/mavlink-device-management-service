package scheduler

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/job"
	"mavlink-device-management-service/internal/domain/port"
)

type memJobRepo struct {
	mu           sync.Mutex
	due          []job.Job
	taken        map[uuid.UUID]bool
	unscheduled  []job.Job
	nextRunAt    map[uuid.UUID]*time.Time
	listCalls    int
}

func newMemJobRepo(due ...job.Job) *memJobRepo {
	return &memJobRepo{
		due:       due,
		taken:     make(map[uuid.UUID]bool),
		nextRunAt: make(map[uuid.UUID]*time.Time),
	}
}

func (r *memJobRepo) ClaimDue(_ context.Context, _ time.Time, limit int) ([]job.Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []job.Job
	for _, j := range r.due {
		if r.taken[j.ID] {
			continue
		}
		r.taken[j.ID] = true
		out = append(out, j)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (r *memJobRepo) ListUnscheduled(_ context.Context, limit int) ([]job.Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.listCalls++
	var out []job.Job
	for _, j := range r.unscheduled {
		if r.nextRunAt[j.ID] != nil {
			continue
		}
		out = append(out, j)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (r *memJobRepo) Reschedule(_ context.Context, id uuid.UUID, next *time.Time, _ *time.Time, _ job.Status) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextRunAt[id] = next
	return nil
}

type memCreateExecRepo struct {
	mu   sync.Mutex
	ids  []uuid.UUID
	byID map[uuid.UUID]job.Execution
}

func newMemCreateExecRepo() *memCreateExecRepo {
	return &memCreateExecRepo{byID: make(map[uuid.UUID]job.Execution)}
}

func (r *memCreateExecRepo) Create(_ context.Context, e job.Execution) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ids = append(r.ids, e.ID)
	r.byID[e.ID] = e
	return nil
}

func (r *memCreateExecRepo) MarkRunning(context.Context, uuid.UUID, time.Time, int) error {
	return nil
}

func (r *memCreateExecRepo) Complete(context.Context, uuid.UUID, port.ExecutionOutcome) error {
	return nil
}

type fixedPlanner struct {
	next time.Time
}

func (p fixedPlanner) Next(job.Schedule, time.Time) (time.Time, bool, error) {
	return p.next, true, nil
}

func TestClaimDue_ConcurrentOnlyOneExecution(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	j := sampleJob(5)
	j.NextRunAt = &now

	jobs := newMemJobRepo(j)
	execs := newMemCreateExecRepo()
	ex := NewExecutor(memTx{}, execs, newMemLock(), NewRegistry(), "i", time.Second)
	s, err := New(memTx{}, jobs, execs, fixedPlanner{next: now.Add(time.Hour)}, ex, Config{
		PollInterval: time.Second, BatchSize: 10, MaxConcurrentJobs: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return now }

	var wg sync.WaitGroup
	var mu sync.Mutex
	var all []Claim
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			claims, err := s.ClaimDue(context.Background())
			if err != nil {
				t.Errorf("claim: %v", err)
				return
			}
			mu.Lock()
			all = append(all, claims...)
			mu.Unlock()
		}()
	}
	wg.Wait()

	if len(all) != 1 {
		t.Fatalf("expected 1 claim total, got %d", len(all))
	}
	if len(execs.ids) != 1 {
		t.Fatalf("expected 1 execution row, got %d", len(execs.ids))
	}
}

func TestSchedulerConfig_Validate(t *testing.T) {
	t.Parallel()
	if err := (Config{}).validate(); err == nil {
		t.Fatal("expected error")
	}
	cfg := Config{PollInterval: time.Second, BatchSize: 1, MaxConcurrentJobs: 1}
	if err := cfg.validate(); err != nil {
		t.Fatal(err)
	}
}

func TestPlanUnscheduled_PagesBeyondBatchSize(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	jobs := newMemJobRepo()
	for range 3 {
		j := sampleJob(5)
		j.NextRunAt = nil
		jobs.unscheduled = append(jobs.unscheduled, j)
	}
	execs := newMemCreateExecRepo()
	ex := NewExecutor(memTx{}, execs, newMemLock(), NewRegistry(), "i", time.Second)
	s, err := New(memTx{}, jobs, execs, fixedPlanner{next: now.Add(time.Hour)}, ex, Config{
		PollInterval: time.Second, BatchSize: 1, MaxConcurrentJobs: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return now }

	if err := s.planUnscheduled(context.Background()); err != nil {
		t.Fatal(err)
	}

	jobs.mu.Lock()
	defer jobs.mu.Unlock()
	if jobs.listCalls < 3 {
		t.Fatalf("expected multiple list pages, got %d calls", jobs.listCalls)
	}
	for _, j := range jobs.unscheduled {
		if jobs.nextRunAt[j.ID] == nil {
			t.Fatalf("job %s still unscheduled", j.ID)
		}
	}
}
