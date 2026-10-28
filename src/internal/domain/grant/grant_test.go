package grant_test

import (
	"testing"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
)

var (
	testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	deviceID  = uuid.MustParse("0193b000-0000-7000-8000-000000000001")
	gcsID     = uuid.MustParse("0193b000-0000-7000-8000-000000000002")
)

func TestNew_UsesActor(t *testing.T) {
	t.Parallel()
	got, err := grant.New(deviceID, gcsID, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if got.CreatedBy != testActor || got.UpdatedBy != testActor {
		t.Fatalf("actors: %+v", got)
	}
	if got.CreatedBy == identity.SystemActorID {
		t.Fatal("created_by must not be SystemActorID")
	}
}

func TestNew_RejectsNilActor(t *testing.T) {
	t.Parallel()
	_, err := grant.New(deviceID, gcsID, uuid.Nil)
	if err != domain.ErrInvalidCreatedBy {
		t.Fatalf("got %v", err)
	}
}

func TestDeactivateActivate_UsesActor(t *testing.T) {
	t.Parallel()
	got, err := grant.New(deviceID, gcsID, testActor)
	if err != nil {
		t.Fatal(err)
	}
	other := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	if err := got.Deactivate(other); err != nil {
		t.Fatal(err)
	}
	if got.UpdatedBy != other || got.DeactivatedBy == nil || *got.DeactivatedBy != other {
		t.Fatalf("deactivate actors: %+v", got)
	}
	if err := got.Activate(testActor); err != nil {
		t.Fatal(err)
	}
	if got.UpdatedBy != testActor || got.DeactivatedBy != nil {
		t.Fatalf("activate actors: %+v", got)
	}
}
