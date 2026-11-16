package config

import (
	"strings"
	"testing"
)

func TestValidate_SocketEnabledRequiresPathAndKey(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Socket.Enabled = true
	cfg.Socket.Path = "/wrong"
	cfg.Socket.Adapter.Key = ""
	err := cfg.Validate("local")
	if err == nil {
		t.Fatal("expected validation error")
	}
	msg := err.Error()
	for _, want := range []string{"socket.path", "socket.adapter.key"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("missing %s in %q", want, msg)
		}
	}
}

func TestValidate_SocketEnabledOK(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Socket.Enabled = true
	cfg.Socket.Path = "/socket.io"
	cfg.Socket.Adapter.Key = "mavlink-management-socket.io"
	cfg.Socket.HeartbeatInterval = mustDuration("25s")
	cfg.Socket.UserPresence = SocketUserPresenceConfig{
		RedisKeyPrefix:        "user:presence:",
		RedisTTL:              mustDuration("90s"),
		ActivityTouchInterval: mustDuration("5m"),
	}
	if err := cfg.Validate("local"); err != nil {
		t.Fatal(err)
	}
}

func TestValidate_SocketEnabledRequiresUserPresence(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Socket.Enabled = true
	cfg.Socket.Path = "/socket.io"
	cfg.Socket.Adapter.Key = "mavlink-management-socket.io"
	err := cfg.Validate("local")
	if err == nil {
		t.Fatal("expected validation error")
	}
	msg := err.Error()
	for _, want := range []string{
		"socket.heartbeat_interval",
		"socket.user_presence.redis_key_prefix",
		"socket.user_presence.redis_ttl",
		"socket.user_presence.activity_touch_interval",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("missing %s in %q", want, msg)
		}
	}
}

func TestValidate_SocketDisabledSkipsPathKey(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Socket.Enabled = false
	cfg.Socket.Path = ""
	cfg.Socket.Adapter.Key = ""
	if err := cfg.Validate("local"); err != nil {
		t.Fatal(err)
	}
}

func TestValidate_SocketUserPresenceRedisTTLTooShort(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Socket.Enabled = true
	cfg.Socket.Path = "/socket.io"
	cfg.Socket.Adapter.Key = "mavlink-management-socket.io"
	cfg.Socket.UserPresence = SocketUserPresenceConfig{
		RedisKeyPrefix:        "user:presence:",
		RedisTTL:              mustDuration("30s"),
		ActivityTouchInterval: mustDuration("5m"),
	}
	err := cfg.Validate("local")
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !strings.Contains(err.Error(), "socket.user_presence.redis_ttl") {
		t.Fatalf("got %q", err)
	}
}
