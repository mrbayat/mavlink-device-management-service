package realtime

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

// DisconnectSession emits session_ended then force-closes sockets in session:{sessionID}.
func (s *Server) DisconnectSession(_ context.Context, userID, sessionID uuid.UUID) error {
	if s == nil || s.io == nil || sessionID == uuid.Nil {
		return nil
	}
	s.endRoom(SessionRoom(sessionID), SessionEndedReasonLogout)
	slog.Info("socket session disconnected",
		"user_id", userID.String(),
		"session_id", sessionID.String(),
		"reason", SessionEndedReasonLogout,
	)
	return nil
}

// DisconnectUser emits session_ended then force-closes sockets in user:{userID}.
func (s *Server) DisconnectUser(_ context.Context, userID uuid.UUID) error {
	if s == nil || s.io == nil || userID == uuid.Nil {
		return nil
	}
	s.endRoom(UserRoom(userID), SessionEndedReasonPasswordChanged)
	slog.Info("socket user disconnected",
		"user_id", userID.String(),
		"reason", SessionEndedReasonPasswordChanged,
	)
	return nil
}

func (s *Server) endRoom(room socketio.Room, reason string) {
	to := s.io.To(room)
	if err := to.Emit(EventSessionEnded, SessionEnded{Reason: reason}); err != nil {
		slog.Warn("socket session_ended emit failed", "room", string(room), "err", err)
	}
	to.DisconnectSockets(true)
}
