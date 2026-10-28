package policy_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/policy"
)

func TestBuildSnapshot(t *testing.T) {
	t.Parallel()
	devA := ident(mustUUID("0193b000-0000-7000-8000-000000000001"), identity.RoleDevice, identity.StatusActive, "aa")
	devB := ident(mustUUID("0193b000-0000-7000-8000-000000000003"), identity.RoleDevice, identity.StatusActive, "bb")
	gcsA := ident(mustUUID("0193b000-0000-7000-8000-000000000002"), identity.RoleGCS, identity.StatusActive, "cc")
	inactiveDev := ident(mustUUID("0193b000-0000-7000-8000-000000000004"), identity.RoleDevice, identity.StatusInactive, "dd")
	inactiveGCS := ident(mustUUID("0193b000-0000-7000-8000-000000000005"), identity.RoleGCS, identity.StatusInactive, "ee")

	activeGrant := gnt(devA.ID, gcsA.ID, grant.StatusActive)
	inactiveGrant := gnt(devB.ID, gcsA.ID, grant.StatusInactive)
	halfDead := gnt(inactiveDev.ID, gcsA.ID, grant.StatusActive)
	otherHalf := gnt(devA.ID, inactiveGCS.ID, grant.StatusActive)
	wrongRole := gnt(gcsA.ID, devA.ID, grant.StatusActive)

	got := policy.BuildSnapshot(
		[]identity.Identity{gcsA, inactiveDev, devB, inactiveGCS, devA},
		[]grant.Grant{inactiveGrant, halfDead, activeGrant, otherHalf, wrongRole},
	)

	if len(got.Identities) != 3 {
		t.Fatalf("identities=%d want 3", len(got.Identities))
	}
	if got.Identities[0].ID != devA.ID.String() || got.Identities[1].ID != gcsA.ID.String() || got.Identities[2].ID != devB.ID.String() {
		t.Fatalf("identity order: %+v", got.Identities)
	}
	if got.Identities[0].Role != "device" || got.Identities[1].Role != "gcs" {
		t.Fatalf("roles: %+v", got.Identities)
	}
	if len(got.Grants) != 1 {
		t.Fatalf("grants=%d want 1", len(got.Grants))
	}
	if got.Grants[0].Device != devA.ID.String() || got.Grants[0].GCS != gcsA.ID.String() || got.Grants[0].Mode != grant.ModeFullDuplex {
		t.Fatalf("grant: %+v", got.Grants[0])
	}

	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, banned := range []string{"display_name", "description", "DEVICE", "GCS", "inactiveDev"} {
		if strings.Contains(s, banned) {
			t.Fatalf("snapshot must not contain %q", banned)
		}
	}
	if strings.Contains(s, inactiveDev.ID.String()) || strings.Contains(s, inactiveGCS.ID.String()) || strings.Contains(s, devB.ID.String()+`","gcs"`) {
		t.Fatal("inactive identity or grant leaked into snapshot json")
	}
}

func TestBuildSnapshot_DropsEmptyFingerprint(t *testing.T) {
	t.Parallel()
	dev := ident(mustUUID("0193b000-0000-7000-8000-000000000021"), identity.RoleDevice, identity.StatusActive, "")
	gcs := ident(mustUUID("0193b000-0000-7000-8000-000000000022"), identity.RoleGCS, identity.StatusActive, "cc")
	got := policy.BuildSnapshot(
		[]identity.Identity{dev, gcs},
		[]grant.Grant{gnt(dev.ID, gcs.ID, grant.StatusActive)},
	)
	if len(got.Identities) != 1 || got.Identities[0].ID != gcs.ID.String() {
		t.Fatalf("identities=%+v", got.Identities)
	}
	if len(got.Grants) != 0 {
		t.Fatalf("orphan grant leaked: %+v", got.Grants)
	}
	dev.Fingerprint = "aa"
	got = policy.BuildSnapshot(
		[]identity.Identity{dev, gcs},
		[]grant.Grant{gnt(dev.ID, gcs.ID, grant.StatusActive)},
	)
	if len(got.Identities) != 2 || len(got.Grants) != 1 {
		t.Fatalf("after fingerprint: identities=%d grants=%d", len(got.Identities), len(got.Grants))
	}
}

func TestBuildSnapshot_Empty(t *testing.T) {
	t.Parallel()
	got := policy.BuildSnapshot(nil, nil)
	if got.Identities == nil || got.Grants == nil {
		t.Fatal("empty snapshot arrays must not be nil")
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"identities":[],"grants":[]}` {
		t.Fatalf("empty json: %s", raw)
	}
}

func TestBuildSnapshot_GrantSort(t *testing.T) {
	t.Parallel()
	d1 := ident(mustUUID("0193b000-0000-7000-8000-000000000010"), identity.RoleDevice, identity.StatusActive, "a1")
	d2 := ident(mustUUID("0193b000-0000-7000-8000-000000000011"), identity.RoleDevice, identity.StatusActive, "a2")
	g1 := ident(mustUUID("0193b000-0000-7000-8000-000000000012"), identity.RoleGCS, identity.StatusActive, "b1")
	g2 := ident(mustUUID("0193b000-0000-7000-8000-000000000013"), identity.RoleGCS, identity.StatusActive, "b2")
	got := policy.BuildSnapshot(
		[]identity.Identity{d2, d1, g2, g1},
		[]grant.Grant{gnt(d2.ID, g1.ID, grant.StatusActive), gnt(d1.ID, g2.ID, grant.StatusActive), gnt(d1.ID, g1.ID, grant.StatusActive)},
	)
	if len(got.Grants) != 3 {
		t.Fatalf("grants=%d", len(got.Grants))
	}
	if got.Grants[0].Device != d1.ID.String() || got.Grants[0].GCS != g1.ID.String() {
		t.Fatalf("first %+v", got.Grants[0])
	}
	if got.Grants[1].Device != d1.ID.String() || got.Grants[1].GCS != g2.ID.String() {
		t.Fatalf("second %+v", got.Grants[1])
	}
	if got.Grants[2].Device != d2.ID.String() {
		t.Fatalf("third %+v", got.Grants[2])
	}
}

func ident(id uuid.UUID, role identity.Role, status identity.Status, fp string) identity.Identity {
	return identity.Identity{ID: id, Role: role, Status: status, Fingerprint: fp, DisplayName: "hidden", Description: "hidden"}
}

func gnt(device, gcs uuid.UUID, status grant.Status) grant.Grant {
	return grant.Grant{DeviceID: device, GCSID: gcs, Mode: grant.ModeFullDuplex, Status: status}
}

func mustUUID(s string) uuid.UUID {
	return uuid.MustParse(s)
}
