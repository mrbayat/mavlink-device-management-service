package realtime

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewClientConfig_HeartbeatIntervalMs(t *testing.T) {
	t.Parallel()
	got := NewClientConfig(25 * time.Second)
	if got.HeartbeatIntervalMs != 25_000 {
		t.Fatalf("got %d", got.HeartbeatIntervalMs)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"heartbeat_interval_ms":25000}` {
		t.Fatalf("json=%s", raw)
	}
}

func TestNewClientConfig_FallbackWhenNonPositive(t *testing.T) {
	t.Parallel()
	got := NewClientConfig(0)
	if got.HeartbeatIntervalMs != 25_000 {
		t.Fatalf("got %d", got.HeartbeatIntervalMs)
	}
}

func TestEventConfigName(t *testing.T) {
	t.Parallel()
	if EventConfig != "config" {
		t.Fatalf("got %q", EventConfig)
	}
}
