package config

import (
	"strings"
	"testing"
)

func TestValidate_SchedulerRequiredWhenEnabled(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Scheduler.Enabled = true
	cfg.Scheduler.PollInterval = 0
	cfg.Scheduler.BatchSize = 0
	cfg.Scheduler.MaxConcurrentJobs = 0
	cfg.Scheduler.LockGrace = 0
	err := cfg.Validate("local")
	if err == nil {
		t.Fatal("expected validation error")
	}
	msg := err.Error()
	for _, want := range []string{
		"scheduler.poll_interval",
		"scheduler.lock_grace",
		"scheduler.lock_key_prefix",
		"scheduler.batch_size",
		"scheduler.max_concurrent_jobs",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("missing %s in %q", want, msg)
		}
	}
}

func TestValidate_SchedulerOptionalWhenDisabled(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Scheduler.Enabled = false
	cfg.Scheduler.PollInterval = 0
	cfg.Scheduler.BatchSize = 0
	if err := cfg.Validate("local"); err != nil {
		t.Fatal(err)
	}
}

func TestValidate_SchedulerOK(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Scheduler = SchedulerConfig{
		Enabled:           true,
		PollInterval:      mustDuration("5s"),
		BatchSize:         10,
		MaxConcurrentJobs: 4,
		LockGrace:         mustDuration("30s"),
		LockKeyPrefix:     "job:lock:",
	}
	if err := cfg.Validate("local"); err != nil {
		t.Fatal(err)
	}
}
