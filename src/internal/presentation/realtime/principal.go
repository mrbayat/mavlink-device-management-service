package realtime

import (
	"github.com/google/uuid"

	"mavlink-device-management-service/internal/presentation/http/middleware"

	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

// every socket event requires an authenticated socket (Principal stored after AccessAuth).

func setSocketPrincipal(s *socketio.Socket, p middleware.Principal) {
	if s == nil || p.UserID == uuid.Nil {
		return
	}
	s.SetData(p)
}

func socketPrincipal(s *socketio.Socket) (middleware.Principal, bool) {
	if s == nil {
		return middleware.Principal{}, false
	}
	p, ok := s.Data().(middleware.Principal)
	if !ok || p.UserID == uuid.Nil {
		return middleware.Principal{}, false
	}
	return p, true
}
