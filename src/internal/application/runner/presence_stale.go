package runner

import (
	"context"
	"encoding/json"
	"fmt"

	apppresence "mavlink-device-management-service/internal/application/presence"
	"mavlink-device-management-service/internal/domain/job"
)

// PresenceStaleAction is the target_action for presence orphan recovery.
const PresenceStaleAction = "presence-stale-recovery"

// PresenceStale runs StaleRecovery for one scheduler claim.
type PresenceStale struct {
	recovery *apppresence.StaleRecovery
}

// NewPresenceStale wraps the presence stale recovery use-case.
func NewPresenceStale(recovery *apppresence.StaleRecovery) PresenceStale {
	return PresenceStale{recovery: recovery}
}

func (r PresenceStale) Run(ctx context.Context, in job.Invocation) ([]byte, error) {
	if r.recovery == nil {
		return nil, fmt.Errorf("presence stale recovery is not configured")
	}
	cfg, err := apppresence.ParseStaleConfig(in.Job.Payload)
	if err != nil {
		return nil, err
	}
	result, err := r.recovery.Recover(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return json.Marshal(result)
}
