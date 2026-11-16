package realtime

import (
	"log/slog"
	"net/http"
	"time"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/middleware"

	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

// AccessAuth rejects handshakes without a valid Admin/Superadmin access cookie.
func AccessAuth(codec auth.TokenCodec, cookieName string, roles ...user.Role) socketio.NamespaceMiddleware {
	if len(roles) == 0 {
		roles = []user.Role{user.RoleAdmin, user.RoleSuperadmin}
	}
	return func(s *socketio.Socket, next func(*socketio.ExtendedError)) {
		req := handshakeRequest(s)
		p, err := middleware.AuthenticateAccessCookie(req, codec, cookieName, time.Now().UTC())
		if err != nil {
			slog.Info("socket handshake rejected", "reason", "unauthorized")
			next(socketio.NewExtendedError("unauthorized", nil))
			return
		}
		if err := middleware.AuthorizeRoles(p, roles...); err != nil {
			slog.Info("socket handshake rejected", "reason", "forbidden", "user_id", p.UserID.String())
			next(socketio.NewExtendedError("forbidden", nil))
			return
		}
		slog.Info("socket connected", "user_id", p.UserID.String(), "role", string(p.Role))
		next(nil)
	}
}

// AuthenticateRequest is the unit-testable cookie+role gate used by AccessAuth.
func AuthenticateRequest(r *http.Request, codec auth.TokenCodec, cookieName string, now time.Time, roles ...user.Role) error {
	p, err := middleware.AuthenticateAccessCookie(r, codec, cookieName, now)
	if err != nil {
		return err
	}
	if err := middleware.AuthorizeRoles(p, roles...); err != nil {
		return err
	}
	return nil
}

func handshakeRequest(s *socketio.Socket) *http.Request {
	if s == nil {
		return nil
	}
	ctx := s.Request()
	if ctx == nil {
		return nil
	}
	return ctx.Request()
}
