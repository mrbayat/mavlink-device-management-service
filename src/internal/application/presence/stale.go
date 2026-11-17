package presence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/port"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

const (
	defaultStaleMinAge    = 45 * time.Second
	defaultStaleBatchSize = 200
)

// StaleConfig is optional JSON on the job payload.
type StaleConfig struct {
	MinAge    time.Duration
	BatchSize int
}

type stalePayload struct {
	MinAge    string `json:"min_age"`
	BatchSize int    `json:"batch_size"`
}

// ParseStaleConfig reads job payload defaults when fields are missing or empty.
func ParseStaleConfig(raw []byte) (StaleConfig, error) {
	cfg := StaleConfig{MinAge: defaultStaleMinAge, BatchSize: defaultStaleBatchSize}
	if len(raw) == 0 {
		return cfg, nil
	}
	var p stalePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return StaleConfig{}, fmt.Errorf("decode presence stale payload: %w", err)
	}
	if p.BatchSize > 0 {
		cfg.BatchSize = p.BatchSize
	}
	if s := p.MinAge; s != "" {
		d, err := time.ParseDuration(s)
		if err != nil {
			return StaleConfig{}, fmt.Errorf("decode presence stale min_age: %w", err)
		}
		if d <= 0 {
			return StaleConfig{}, fmt.Errorf("presence stale min_age must be positive")
		}
		cfg.MinAge = d
	}
	return cfg, nil
}

// StaleResult is stored on job_executions.result.
type StaleResult struct {
	Scanned        int         `json:"scanned"`
	Closed         int         `json:"closed"`
	SkippedAlive   int         `json:"skipped_alive"`
	SkippedRace    int         `json:"skipped_race"`
	ClosedSessions []uuid.UUID `json:"closed_sessions,omitempty"`
	DeadRouters    []uuid.UUID `json:"dead_routers,omitempty"`
	MinAge         string      `json:"min_age"`
	BatchSize      int         `json:"batch_size"`
	FinishedAt     string      `json:"finished_at"`
}

// StaleRecovery closes open presence rows whose router instance heartbeat is gone.
type StaleRecovery struct {
	tx     port.Tx
	rows   port.PresenceConnectionRepository
	status port.PresenceEndpointStatusRepository
	live   port.PresenceRouterLiveness
	notify *deviceNotifier
	now    func() time.Time
}

// NewStaleRecovery wires Postgres presence rows/status and Redis router liveness.
// dmLinks and gcs may be nil; then device broadcasts are skipped.
func NewStaleRecovery(
	tx port.Tx,
	rows port.PresenceConnectionRepository,
	status port.PresenceEndpointStatusRepository,
	live port.PresenceRouterLiveness,
	dmLinks port.DMLinkRepository,
	gcs port.GCSControllerRepository,
) *StaleRecovery {
	return &StaleRecovery{
		tx:     tx,
		rows:   rows,
		status: status,
		live:   live,
		notify: &deviceNotifier{dmLinks: dmLinks, gcs: gcs},
		now:    func() time.Time { return time.Now().UTC() },
	}
}

// SetDeviceConnectionBroadcaster attaches optional socket broadcast (may be nil).
func (s *StaleRecovery) SetDeviceConnectionBroadcaster(b DeviceConnectionBroadcaster) {
	if s == nil {
		return
	}
	s.notify.setBroadcaster(b)
}

// Recover scans one batch of open rows older than min_age and closes orphans.
func (s *StaleRecovery) Recover(ctx context.Context, cfg StaleConfig) (StaleResult, error) {
	now := s.now()
	olderThan := now.Add(-cfg.MinAge)
	rows, err := s.rows.ListOpenOlderThan(ctx, olderThan, cfg.BatchSize)
	if err != nil {
		return StaleResult{}, err
	}

	result := StaleResult{
		Scanned:   len(rows),
		MinAge:    cfg.MinAge.String(),
		BatchSize: cfg.BatchSize,
	}
	aliveCache := make(map[uuid.UUID]bool)
	deadSeen := make(map[uuid.UUID]struct{})

	for _, row := range rows {
		alive, ok := aliveCache[row.RouterInstanceID]
		if !ok {
			alive, err = s.live.Alive(ctx, row.RouterInstanceID)
			if err != nil {
				return StaleResult{}, err
			}
			aliveCache[row.RouterInstanceID] = alive
		}
		if alive {
			result.SkippedAlive++
			continue
		}
		if _, seen := deadSeen[row.RouterInstanceID]; !seen {
			deadSeen[row.RouterInstanceID] = struct{}{}
			result.DeadRouters = append(result.DeadRouters, row.RouterInstanceID)
		}

		var applied bool
		err := s.tx.WithTx(ctx, func(ctx context.Context) error {
			if err := s.rows.Close(ctx, row.SessionID, now, dompresence.ReasonStale, uuid.Nil); err != nil {
				return err
			}
			ok, err := s.status.MarkOfflineIfSession(
				ctx,
				row.EndpointType,
				row.EndpointID,
				row.SessionID,
				row.RouterInstanceID,
				now,
				dompresence.ReasonStale,
			)
			if err != nil {
				return err
			}
			applied = ok
			return nil
		})
		if errors.Is(err, domain.ErrPresenceConnectionNotFound) {
			result.SkippedRace++
			continue
		}
		if err != nil {
			return StaleResult{}, err
		}
		result.Closed++
		result.ClosedSessions = append(result.ClosedSessions, row.SessionID)
		if applied {
			s.notify.notify(ctx, row.EndpointType, row.EndpointID, DeviceStatusDisconnected)
		}
	}

	result.FinishedAt = now.Format(time.RFC3339Nano)
	return result, nil
}
