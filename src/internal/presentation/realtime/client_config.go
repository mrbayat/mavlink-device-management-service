package realtime

import (
	"log/slog"
	"time"

	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

const (
	// EventConfig is the server→client event that carries runtime socket settings.
	EventConfig = "config"

	defaultHeartbeatIntervalMs int64 = 25_000
)

// ClientConfig is pushed once after an authenticated socket connects.
type ClientConfig struct {
	HeartbeatIntervalMs int64 `json:"heartbeat_interval_ms"`
}

// NewClientConfig builds the wire config from the configured heartbeat interval.
func NewClientConfig(heartbeatInterval time.Duration) ClientConfig {
	ms := heartbeatInterval.Milliseconds()
	if ms < 1 {
		ms = defaultHeartbeatIntervalMs
	}
	return ClientConfig{HeartbeatIntervalMs: ms}
}

func emitClientConfig(s *socketio.Socket, heartbeatInterval time.Duration) {
	if s == nil {
		return
	}
	if err := s.Emit(EventConfig, NewClientConfig(heartbeatInterval)); err != nil {
		slog.Warn("socket config emit failed", "err", err)
	}
}
