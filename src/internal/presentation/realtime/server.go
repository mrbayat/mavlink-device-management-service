package realtime

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
	sioredis "github.com/zishang520/socket.io/adapters/redis/v3"
	sioadapter "github.com/zishang520/socket.io/adapters/redis/v3/adapter"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain/user"
	cacheredis "mavlink-device-management-service/internal/infrastructure/cache/redis"
)

// Server is the Socket.IO infrastructure endpoint (auth + Redis adapter only).
type Server struct {
	path        string
	io          *socketio.Server
	handler     http.Handler
	pub         *goredis.Client
	sub         *goredis.Client
	cancelRedis context.CancelFunc
	presence    Presence
}

// Options wires auth and Redis for the Socket.IO server.
type Options struct {
	Config     config.SocketConfig
	RedisOpts  *goredis.Options
	Codec      auth.TokenCodec
	CookieName string
	Presence   Presence
}

// New builds a Socket.IO server with Redis adapter and cookie auth middleware.
// On connect, authenticated sockets join session and user rooms for force-disconnect.
func New(opts Options) (*Server, error) {
	path := strings.TrimSpace(opts.Config.Path)
	if path != "/socket.io" {
		return nil, fmt.Errorf("socket path must be /socket.io, got %q", opts.Config.Path)
	}
	key := strings.TrimSpace(opts.Config.Adapter.Key)
	if key == "" {
		return nil, fmt.Errorf("socket adapter key is required")
	}
	if opts.Codec == nil {
		return nil, fmt.Errorf("socket auth codec is required")
	}
	cookieName := strings.TrimSpace(opts.CookieName)
	if cookieName == "" {
		return nil, fmt.Errorf("socket cookie name is required")
	}
	if opts.RedisOpts == nil {
		return nil, fmt.Errorf("socket redis options are required")
	}

	pub := goredis.NewClient(cloneRedisOptions(opts.RedisOpts))
	sub := goredis.NewClient(cloneRedisOptions(opts.RedisOpts))
	ctx, cancel := context.WithCancel(context.Background())

	dialTimeout := opts.RedisOpts.DialTimeout
	if dialTimeout <= 0 {
		dialTimeout = 5 * time.Second
	}
	pingCtx, pingCancel := context.WithTimeout(ctx, dialTimeout)
	if err := pub.Ping(pingCtx).Err(); err != nil {
		pingCancel()
		cancel()
		_ = pub.Close()
		_ = sub.Close()
		return nil, fmt.Errorf("socket redis pub ping: %w", err)
	}
	if err := sub.Ping(pingCtx).Err(); err != nil {
		pingCancel()
		cancel()
		_ = pub.Close()
		_ = sub.Close()
		return nil, fmt.Errorf("socket redis sub ping: %w", err)
	}
	pingCancel()

	redisClient := sioredis.NewRedisClientWithSub(ctx, pub, sub)
	adapterOpts := sioadapter.DefaultRedisAdapterOptions()
	adapterOpts.SetKey(key)

	serverOpts := socketio.DefaultServerOptions()
	serverOpts.SetPath(path)
	serverOpts.SetAdapter(&sioadapter.RedisAdapterBuilder{
		Redis: redisClient,
		Opts:  adapterOpts,
	})

	io := socketio.NewServer(nil, serverOpts)
	io.Use(AccessAuth(opts.Codec, cookieName, user.RoleAdmin, user.RoleSuperadmin, user.RoleOperator))
	presence := opts.Presence
	heartbeatInterval := opts.Config.HeartbeatInterval.Duration()
	io.On("connection", func(args ...any) {
		if len(args) == 0 {
			return
		}
		s, ok := args[0].(*socketio.Socket)
		if !ok || s == nil {
			return
		}
		// Events are registered only after AccessAuth has accepted the handshake.
		registerAuthenticatedEvents(s, presence)
		joinPrincipalRooms(s)
		emitClientConfig(s, heartbeatInterval)
		if p, ok := socketPrincipal(s); ok && presence != nil {
			presence.OnSocketConnected(context.Background(), p.UserID)
		}
		s.On("disconnect", func(...any) {
			leaveDevicePresenceRoom(s)
			if p, ok := socketPrincipal(s); ok && presence != nil {
				presence.OnSocketDisconnected(context.Background(), p.UserID)
			}
		})
	})

	return &Server{
		path:        path,
		io:          io,
		handler:     io.ServeHandler(nil),
		pub:         pub,
		sub:         sub,
		cancelRedis: cancel,
		presence:    presence,
	}, nil
}

// Handler returns the Engine.IO/Socket.IO HTTP handler for mux mounting.
func (s *Server) Handler() http.Handler {
	if s == nil {
		return http.NotFoundHandler()
	}
	return s.handler
}

// Path is the configured Engine.IO path (always /socket.io when enabled).
func (s *Server) Path() string {
	if s == nil {
		return ""
	}
	return s.path
}

// Close stops Socket.IO and dedicated Redis pub/sub clients.
func (s *Server) Close() error {
	if s == nil {
		return nil
	}
	if s.io != nil {
		done := make(chan struct{})
		s.io.Close(func(error) { close(done) })
		<-done
		s.io = nil
	}
	if s.cancelRedis != nil {
		s.cancelRedis()
		s.cancelRedis = nil
	}
	var first error
	if s.pub != nil {
		if err := s.pub.Close(); err != nil && first == nil {
			first = err
		}
		s.pub = nil
	}
	if s.sub != nil {
		if err := s.sub.Close(); err != nil && first == nil {
			first = err
		}
		s.sub = nil
	}
	return first
}

func cloneRedisOptions(in *goredis.Options) *goredis.Options {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

// RedisOptionsFromConfig builds dedicated go-redis options from service config.
func RedisOptionsFromConfig(cfg *config.Config) (*goredis.Options, error) {
	return cacheredis.Options(cfg)
}
