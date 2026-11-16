package realtime

import (
	"github.com/google/uuid"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

func SessionRoom(sessionID uuid.UUID) socketio.Room {
	return socketio.Room("session:" + sessionID.String())
}

func UserRoom(userID uuid.UUID) socketio.Room {
	return socketio.Room("user:" + userID.String())
}

func joinPrincipalRooms(s *socketio.Socket) {
	p, ok := socketPrincipal(s)
	if !ok {
		return
	}
	if p.SessionID != uuid.Nil {
		s.Join(SessionRoom(p.SessionID))
	}
	s.Join(UserRoom(p.UserID))
}
