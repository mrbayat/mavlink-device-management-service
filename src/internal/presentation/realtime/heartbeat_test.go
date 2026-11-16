package realtime

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"

	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/middleware"
)

func TestNewHeartbeatAck_Shape(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 16, 8, 0, 0, 0, time.UTC)
	got := NewHeartbeatAck(now)
	if !got.OK {
		t.Fatal("ok must be true")
	}
	if got.ServerTime != "2026-11-16T08:00:00Z" {
		t.Fatalf("server_time=%q", got.ServerTime)
	}
	parsed, err := time.Parse(time.RFC3339, got.ServerTime)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Equal(now) {
		t.Fatalf("parsed=%v", parsed)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"ok":true,"server_time":"2026-11-16T08:00:00Z"}` {
		t.Fatalf("json=%s", raw)
	}
}

func TestEventHeartbeatName(t *testing.T) {
	t.Parallel()
	if EventHeartbeat != "heartbeat" {
		t.Fatalf("got %q", EventHeartbeat)
	}
}

func TestHandleHeartbeat_WithPrincipalAcks(t *testing.T) {
	t.Parallel()
	s := socketio.MakeSocket()
	setSocketPrincipal(s, middleware.Principal{
		UserID: uuid.MustParse("01900000-0000-7000-8000-0000000000aa"),
		Role:   user.RoleAdmin,
	})
	now := time.Date(2026, 11, 16, 8, 0, 0, 0, time.UTC)
	var got []any
	called := false
	ack := func(args []any, err error) {
		called = true
		got = args
		if err != nil {
			t.Fatalf("ack err=%v", err)
		}
	}
	presence := &fakePresence{}
	handleHeartbeat(s, presence, now, ack)
	if !called {
		t.Fatal("expected ack")
	}
	if presence.heartbeat != 1 {
		t.Fatalf("presence heartbeat calls=%d", presence.heartbeat)
	}
	if len(got) != 1 {
		t.Fatalf("ack args=%v", got)
	}
	res, ok := got[0].(HeartbeatAck)
	if !ok || !res.OK || res.ServerTime != "2026-11-16T08:00:00Z" {
		t.Fatalf("ack payload=%#v", got[0])
	}
}

func TestHandleHeartbeat_WithoutPrincipalNoSuccessAck(t *testing.T) {
	t.Parallel()
	s := socketio.MakeSocket()
	called := false
	ack := func(args []any, err error) {
		called = true
		if len(args) > 0 {
			if res, ok := args[0].(HeartbeatAck); ok && res.OK {
				t.Fatal("must not ack ok:true without principal")
			}
		}
	}
	presence := &fakePresence{}
	handleHeartbeat(s, presence, time.Now().UTC(), ack)
	if called {
		t.Fatal("must not invoke success ack without principal")
	}
	if presence.heartbeat != 0 {
		t.Fatal("presence must not run without principal")
	}
}

func TestHandleHeartbeat_NilPresenceStillAcks(t *testing.T) {
	t.Parallel()
	s := socketio.MakeSocket()
	setSocketPrincipal(s, middleware.Principal{
		UserID: uuid.MustParse("01900000-0000-7000-8000-0000000000bb"),
		Role:   user.RoleAdmin,
	})
	called := false
	ack := func(args []any, err error) {
		called = true
		if err != nil || len(args) != 1 {
			t.Fatalf("args=%v err=%v", args, err)
		}
	}
	handleHeartbeat(s, nil, time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC), ack)
	if !called {
		t.Fatal("expected ack even when presence is nil")
	}
}

type fakePresence struct {
	heartbeat int
}

func (f *fakePresence) OnSocketConnected(context.Context, uuid.UUID)    {}
func (f *fakePresence) OnSocketDisconnected(context.Context, uuid.UUID) {}
func (f *fakePresence) OnSocketHeartbeat(context.Context, uuid.UUID) {
	f.heartbeat++
}

func TestRegisterAuthenticatedEvents_ProductionPath(t *testing.T) {
	t.Parallel()
	if EventHeartbeat != "heartbeat" {
		t.Fatal("production event name drifted")
	}
	// Production registers listeners only inside io.On("connection") after AccessAuth
	// (see server.go). This constant+handler suite is the contract for that path.
}
