package scheduler

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"mavlink-device-management-service/internal/domain/job"
)

// Runner performs the work of one job. Implementations must respect ctx cancellation.
// Returned bytes are stored in job_executions.result and must be valid JSON or nil.
type Runner interface {
	Run(ctx context.Context, in job.Invocation) ([]byte, error)
}

// RunnerFunc adapts a plain function to Runner.
type RunnerFunc func(ctx context.Context, in job.Invocation) ([]byte, error)

func (f RunnerFunc) Run(ctx context.Context, in job.Invocation) ([]byte, error) { return f(ctx, in) }

// Registry maps target_service:target_action to a local Runner.
type Registry struct {
	mu      sync.RWMutex
	runners map[string]Runner
}

func NewRegistry() *Registry {
	return &Registry{runners: make(map[string]Runner)}
}

func (r *Registry) Register(target job.Target, runner Runner) error {
	if target.IsZero() {
		return fmt.Errorf("registry: target service and action are required")
	}
	if runner == nil {
		return fmt.Errorf("registry: runner for %s is nil", target.Key())
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.runners[target.Key()]; exists {
		return fmt.Errorf("registry: target %s is already registered", target.Key())
	}
	r.runners[target.Key()] = runner
	return nil
}

func (r *Registry) Lookup(target job.Target) (Runner, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	runner, ok := r.runners[target.Key()]
	return runner, ok
}

func (r *Registry) Targets() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	keys := make([]string, 0, len(r.runners))
	for k := range r.runners {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
