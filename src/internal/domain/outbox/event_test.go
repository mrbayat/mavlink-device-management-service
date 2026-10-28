package outbox_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/outbox"
	"mavlink-device-management-service/internal/domain/policy"
)

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func TestFromIdentity_UsesActor(t *testing.T) {
	t.Parallel()
	id, err := identity.New(identity.RoleDevice, "311167ae99fb06e79c06ebd255811de17a698bad60993e2dacbfe1cfb7ac5b40", "device-a", "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	ev, err := outbox.FromIdentity(outbox.IdentityCreated, 1, id, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Envelope.ActorID != testActor.String() {
		t.Fatalf("actorId=%q", ev.Envelope.ActorID)
	}
	if ev.Envelope.ActorID == identity.SystemActorID.String() {
		t.Fatal("actorId must not be SystemActorID")
	}
}

func TestFromGrant_UsesActor(t *testing.T) {
	t.Parallel()
	g, err := grant.New(
		uuid.MustParse("0193b000-0000-7000-8000-000000000001"),
		uuid.MustParse("0193b000-0000-7000-8000-000000000002"),
		testActor,
	)
	if err != nil {
		t.Fatal(err)
	}
	ev, err := outbox.FromGrant(outbox.GrantCreated, 1, g, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Envelope.ActorID != testActor.String() {
		t.Fatalf("actorId=%q", ev.Envelope.ActorID)
	}
}

func TestFromPolicy_UsesActor(t *testing.T) {
	t.Parallel()
	pub, err := policy.NewPublication(1, "note", time.Now().UTC(), policy.Snapshot{}, testActor)
	if err != nil {
		t.Fatal(err)
	}
	ev, err := outbox.FromPolicy(1, pub, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Envelope.ActorID != testActor.String() {
		t.Fatalf("actorId=%q", ev.Envelope.ActorID)
	}
}

func TestNew_RejectsNilActor(t *testing.T) {
	t.Parallel()
	_, err := outbox.New(outbox.AggregateIdentity, uuid.MustParse("0193b000-0000-7000-8000-000000000001"), outbox.IdentityCreated, 1, time.Now().UTC(), uuid.Nil, nil)
	if err == nil {
		t.Fatal("expected invalid event")
	}
}
