package policy_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/connection"
	"mavlink-device-management-service/internal/domain/dmlink"
	"mavlink-device-management-service/internal/domain/gcscontroller"
	"mavlink-device-management-service/internal/domain/policy"
)

func TestBuildSnapshot(t *testing.T) {
	t.Parallel()
	linkA := dmLink(mustUUID("0193b000-0000-7000-8000-000000000001"), dmlink.StatusActive, "aa")
	linkB := dmLink(mustUUID("0193b000-0000-7000-8000-000000000003"), dmlink.StatusActive, "bb")
	gcsA := gcs(mustUUID("0193b000-0000-7000-8000-000000000002"), gcscontroller.StatusActive, "cc")
	inactiveLink := dmLink(mustUUID("0193b000-0000-7000-8000-000000000004"), dmlink.StatusInactive, "dd")
	inactiveGCS := gcs(mustUUID("0193b000-0000-7000-8000-000000000005"), gcscontroller.StatusInactive, "ee")

	activeConn := conn(linkA.ID, gcsA.ID, connection.StatusActive)
	inactiveConn := conn(linkB.ID, gcsA.ID, connection.StatusInactive)
	halfDead := conn(inactiveLink.ID, gcsA.ID, connection.StatusActive)
	otherHalf := conn(linkA.ID, inactiveGCS.ID, connection.StatusActive)

	got := policy.BuildSnapshot(
		[]dmlink.Link{inactiveLink, linkB, linkA},
		[]gcscontroller.Controller{inactiveGCS, gcsA},
		[]connection.Connection{inactiveConn, halfDead, activeConn, otherHalf},
	)

	if len(got.RouterConfig.DMLink) != 2 {
		t.Fatalf("dm_link=%d want 2", len(got.RouterConfig.DMLink))
	}
	if got.RouterConfig.DMLink[0].ID != linkA.ID.String() || got.RouterConfig.DMLink[1].ID != linkB.ID.String() {
		t.Fatalf("dm_link order: %+v", got.RouterConfig.DMLink)
	}
	if len(got.RouterConfig.GCSController) != 1 || got.RouterConfig.GCSController[0].ID != gcsA.ID.String() {
		t.Fatalf("gcs_controller=%+v", got.RouterConfig.GCSController)
	}
	if len(got.RouterConfig.Connections) != 1 {
		t.Fatalf("connections=%d want 1", len(got.RouterConfig.Connections))
	}
	if got.RouterConfig.Connections[0].DMLink != linkA.ID.String() ||
		got.RouterConfig.Connections[0].GCS != gcsA.ID.String() ||
		got.RouterConfig.Connections[0].Mode != policy.ConnectionModeFullDuplex {
		t.Fatalf("connection: %+v", got.RouterConfig.Connections[0])
	}

	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, banned := range []string{"display_name", "description", "identities", "grants", `"device"`} {
		if strings.Contains(s, banned) {
			t.Fatalf("snapshot must not contain %q in %s", banned, s)
		}
	}
	if strings.Contains(s, inactiveLink.ID.String()) || strings.Contains(s, inactiveGCS.ID.String()) {
		t.Fatal("inactive endpoint leaked into snapshot json")
	}
}

func TestBuildSnapshot_DropsEmptyFingerprint(t *testing.T) {
	t.Parallel()
	link := dmLink(mustUUID("0193b000-0000-7000-8000-000000000021"), dmlink.StatusActive, "")
	ctrl := gcs(mustUUID("0193b000-0000-7000-8000-000000000022"), gcscontroller.StatusActive, "cc")
	got := policy.BuildSnapshot(
		[]dmlink.Link{link},
		[]gcscontroller.Controller{ctrl},
		[]connection.Connection{conn(link.ID, ctrl.ID, connection.StatusActive)},
	)
	if len(got.RouterConfig.DMLink) != 0 || len(got.RouterConfig.GCSController) != 1 {
		t.Fatalf("endpoints dm=%d gcs=%d", len(got.RouterConfig.DMLink), len(got.RouterConfig.GCSController))
	}
	if len(got.RouterConfig.Connections) != 0 {
		t.Fatalf("orphan connection leaked: %+v", got.RouterConfig.Connections)
	}
	link.Fingerprint = "aa"
	got = policy.BuildSnapshot(
		[]dmlink.Link{link},
		[]gcscontroller.Controller{ctrl},
		[]connection.Connection{conn(link.ID, ctrl.ID, connection.StatusActive)},
	)
	if len(got.RouterConfig.DMLink) != 1 || len(got.RouterConfig.Connections) != 1 {
		t.Fatalf("after fingerprint: dm=%d connections=%d", len(got.RouterConfig.DMLink), len(got.RouterConfig.Connections))
	}
}

func TestBuildSnapshot_Empty(t *testing.T) {
	t.Parallel()
	got := policy.BuildSnapshot(nil, nil, nil)
	if got.RouterConfig.DMLink == nil || got.RouterConfig.GCSController == nil || got.RouterConfig.Connections == nil {
		t.Fatal("empty snapshot arrays must not be nil")
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"router_config":{"dm_link":[],"gcs_controller":[],"connections":[]}}` {
		t.Fatalf("empty json: %s", raw)
	}
}

func TestBuildSnapshot_ConnectionSort(t *testing.T) {
	t.Parallel()
	l1 := dmLink(mustUUID("0193b000-0000-7000-8000-000000000010"), dmlink.StatusActive, "a1")
	l2 := dmLink(mustUUID("0193b000-0000-7000-8000-000000000011"), dmlink.StatusActive, "a2")
	g1 := gcs(mustUUID("0193b000-0000-7000-8000-000000000012"), gcscontroller.StatusActive, "b1")
	g2 := gcs(mustUUID("0193b000-0000-7000-8000-000000000013"), gcscontroller.StatusActive, "b2")
	got := policy.BuildSnapshot(
		[]dmlink.Link{l2, l1},
		[]gcscontroller.Controller{g2, g1},
		[]connection.Connection{
			conn(l2.ID, g1.ID, connection.StatusActive),
			conn(l1.ID, g2.ID, connection.StatusActive),
			conn(l1.ID, g1.ID, connection.StatusActive),
		},
	)
	if len(got.RouterConfig.Connections) != 3 {
		t.Fatalf("connections=%d", len(got.RouterConfig.Connections))
	}
	if got.RouterConfig.Connections[0].DMLink != l1.ID.String() || got.RouterConfig.Connections[0].GCS != g1.ID.String() {
		t.Fatalf("first %+v", got.RouterConfig.Connections[0])
	}
	if got.RouterConfig.Connections[1].DMLink != l1.ID.String() || got.RouterConfig.Connections[1].GCS != g2.ID.String() {
		t.Fatalf("second %+v", got.RouterConfig.Connections[1])
	}
	if got.RouterConfig.Connections[2].DMLink != l2.ID.String() {
		t.Fatalf("third %+v", got.RouterConfig.Connections[2])
	}
}

func TestBuildSnapshot_DropsSoftDeleted(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	link := dmLink(mustUUID("0193b000-0000-7000-8000-000000000031"), dmlink.StatusActive, "aa")
	link.DeletedAt = &now
	ctrl := gcs(mustUUID("0193b000-0000-7000-8000-000000000032"), gcscontroller.StatusActive, "bb")
	got := policy.BuildSnapshot(
		[]dmlink.Link{link},
		[]gcscontroller.Controller{ctrl},
		[]connection.Connection{conn(link.ID, ctrl.ID, connection.StatusActive)},
	)
	if len(got.RouterConfig.DMLink) != 0 || len(got.RouterConfig.Connections) != 0 {
		t.Fatalf("deleted link leaked: %+v", got.RouterConfig)
	}
}

func dmLink(id uuid.UUID, status dmlink.Status, fp string) dmlink.Link {
	return dmlink.Link{ID: id, Status: status, Fingerprint: fp, DisplayName: "hidden"}
}

func gcs(id uuid.UUID, status gcscontroller.Status, fp string) gcscontroller.Controller {
	return gcscontroller.Controller{ID: id, Status: status, Fingerprint: fp, DisplayName: "hidden"}
}

func conn(dmLinkID, gcsID uuid.UUID, status connection.Status) connection.Connection {
	return connection.Connection{DMLinkID: dmLinkID, GCSControllerID: gcsID, Status: status}
}

func mustUUID(s string) uuid.UUID {
	return uuid.MustParse(s)
}
