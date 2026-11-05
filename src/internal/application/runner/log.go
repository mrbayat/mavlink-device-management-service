package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"mavlink-device-management-service/internal/domain/job"
)

// LogAction is the target_action for the smoke log runner.
const LogAction = "log"

type logPayload struct {
	Message string `json:"message"`
}

// Log writes one structured log line per run. It is the pipeline smoke runner.
type Log struct{}

func NewLog() Log { return Log{} }

func (Log) Run(ctx context.Context, in job.Invocation) ([]byte, error) {
	message := in.Job.Name
	if len(in.Job.Payload) > 0 {
		var p logPayload
		if err := json.Unmarshal(in.Job.Payload, &p); err != nil {
			return nil, fmt.Errorf("decode log job payload: %w", err)
		}
		if p.Message != "" {
			message = p.Message
		}
	}

	firedAt := time.Now().UTC()
	slog.InfoContext(ctx, message,
		"job_id", in.Job.ID.String(),
		"job_name", in.Job.Name,
		"fired_at", firedAt,
	)

	return json.Marshal(map[string]any{
		"message":  message,
		"fired_at": firedAt.Format(time.RFC3339Nano),
	})
}
