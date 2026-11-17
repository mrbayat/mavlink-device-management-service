package realtime

import (
	"github.com/google/uuid"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

const roomDevicePresence = "device_presence"

func SessionRoom(sessionID uuid.UUID) socketio.Room {
	return socketio.Room("session:" + sessionID.String())
}

func UserRoom(userID uuid.UUID) socketio.Room {
	return socketio.Room("user:" + userID.String())
}

func DevicePresenceRoom() socketio.Room {
	return socketio.Room(roomDevicePresence)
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
	s.Join(DevicePresenceRoom())
}

func leaveDevicePresenceRoom(s *socketio.Socket) {
	if s == nil {
		return
	}
	s.Leave(DevicePresenceRoom())
}
