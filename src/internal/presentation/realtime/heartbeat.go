package realtime

import (
	"context"
	"log/slog"
	"time"

	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

// EventHeartbeat is the client→server keepalive event name.
const EventHeartbeat = "heartbeat"

// HeartbeatAck is the successful ack payload for EventHeartbeat.
type HeartbeatAck struct {
	OK         bool   `json:"ok"`
	ServerTime string `json:"server_time"`
}

// NewHeartbeatAck builds the locked success ack at now (UTC RFC3339 with Z).
func NewHeartbeatAck(now time.Time) HeartbeatAck {
	return HeartbeatAck{
		OK:         true,
		ServerTime: now.UTC().Format(time.RFC3339),
	}
}

// registerAuthenticatedEvents attaches event listeners that require Principal.
// Call only from the authenticated connection path (after AccessAuth).
func registerAuthenticatedEvents(s *socketio.Socket, presence Presence) {
	s.On(EventHeartbeat, bindHeartbeat(s, presence))
}

func bindHeartbeat(s *socketio.Socket, presence Presence) func(...any) {
	return func(args ...any) {
		handleHeartbeat(s, presence, time.Now().UTC(), args...)
	}
}

// handleHeartbeat acknowledges only when the socket carries an authenticated Principal.
// Missing Principal yields no successful ok:true ack (and no presence side effects).
func handleHeartbeat(s *socketio.Socket, presence Presence, now time.Time, args ...any) {
	ack, _ := extractAck(args)
	p, ok := socketPrincipal(s)
	if !ok {
		slog.Debug("socket heartbeat rejected", "reason", "unauthenticated")
		return
	}
	if presence != nil {
		presence.OnSocketHeartbeat(context.Background(), p.UserID)
	}
	if ack == nil {
		return
	}
	ack([]any{NewHeartbeatAck(now)}, nil)
}

func extractAck(args []any) (socketio.Ack, []any) {
	if len(args) == 0 {
		return nil, args
	}
	if fn, ok := args[len(args)-1].(socketio.Ack); ok {
		return fn, args[:len(args)-1]
	}
	return nil, args
}
