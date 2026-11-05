package connection_test

import (
	"errors"
	"testing"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/connection"
)

func TestDerivePresenceStatus(t *testing.T) {
	t.Parallel()
	cases := []struct {
		dm, gcs bool
		want    connection.PresenceStatus
	}{
		{true, true, connection.PresenceStatusOnline},
		{false, false, connection.PresenceStatusOffline},
		{true, false, connection.PresenceStatusPartial},
		{false, true, connection.PresenceStatusPartial},
	}
	for _, tc := range cases {
		if got := connection.DerivePresenceStatus(tc.dm, tc.gcs); got != tc.want {
			t.Fatalf("dm=%v gcs=%v: got %s want %s", tc.dm, tc.gcs, got, tc.want)
		}
	}
}

func TestParsePresenceStatus(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"online", "OFFLINE", " Partial "} {
		if _, err := connection.ParsePresenceStatus(raw); err != nil {
			t.Fatalf("%q: %v", raw, err)
		}
	}
	if _, err := connection.ParsePresenceStatus("maybe"); !errors.Is(err, domain.ErrInvalidPresenceStatus) {
		t.Fatalf("got %v", err)
	}
}
