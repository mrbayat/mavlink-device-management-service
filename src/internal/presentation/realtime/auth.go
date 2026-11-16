package realtime

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/middleware"

	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

// AccessAuth rejects handshakes without a valid Admin/Superadmin access cookie
// and stores the Principal on the socket for authenticated event handlers.
func AccessAuth(codec auth.TokenCodec, cookieName string, roles ...user.Role) socketio.NamespaceMiddleware {
	if len(roles) == 0 {
		roles = []user.Role{user.RoleAdmin, user.RoleSuperadmin, user.RoleOperator}
	}
	return func(s *socketio.Socket, next func(*socketio.ExtendedError)) {
		p, err := AuthenticateRequest(handshakeRequest(s), codec, cookieName, time.Now().UTC(), roles...)
		if err != nil {
			reason := "unauthorized"
			if errors.Is(err, middleware.ErrForbidden) {
				reason = "forbidden"
			}
			slog.Info("socket handshake rejected", "reason", reason)
			next(socketio.NewExtendedError(reason, nil))
			return
		}
		setSocketPrincipal(s, p)
		slog.Info("socket connected", "user_id", p.UserID.String(), "role", string(p.Role))
		next(nil)
	}
}

// AuthenticateRequest is the unit-testable cookie+role gate used by AccessAuth.
func AuthenticateRequest(r *http.Request, codec auth.TokenCodec, cookieName string, now time.Time, roles ...user.Role) (middleware.Principal, error) {
	p, err := middleware.AuthenticateAccessCookie(r, codec, cookieName, now)
	if err != nil {
		return middleware.Principal{}, err
	}
	if err := middleware.AuthorizeRoles(p, roles...); err != nil {
		return middleware.Principal{}, err
	}
	return p, nil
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
