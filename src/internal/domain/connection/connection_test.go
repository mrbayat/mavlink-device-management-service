package connection_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/connection"
	"mavlink-device-management-service/internal/domain/identity"
)

var (
	testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	testDrone = uuid.MustParse("01900000-0000-7000-8000-0000000000b1")
	testLink  = uuid.MustParse("01900000-0000-7000-8000-0000000000b2")
	testGCS   = uuid.MustParse("01900000-0000-7000-8000-0000000000b3")
)

func TestNew_BuildsConnection(t *testing.T) {
	t.Parallel()
	got, err := connection.New(uuid.Nil, " note ", testDrone, testLink, testGCS, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.ID.Version() != 7 {
		t.Fatalf("id version: %v", got.ID)
	}
	if got.Description != "note" {
		t.Fatalf("description=%q", got.Description)
	}
	if got.DroneID != testDrone || got.DMLinkID != testLink || got.GCSControllerID != testGCS {
		t.Fatalf("refs=%+v", got)
	}
	if got.Status != connection.StatusActive {
		t.Fatalf("status=%s", got.Status)
	}
	if got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatal("active connection must have empty deactivation fields")
	}
	if !got.CreatedAt.Equal(got.UpdatedAt) || got.CreatedAt.Location() != time.UTC {
		t.Fatalf("timestamps: created=%v updated=%v", got.CreatedAt, got.UpdatedAt)
	}
	if got.CreatedBy != testActor || got.UpdatedBy != testActor {
		t.Fatalf("actors: %+v", got)
	}
	if got.CreatedBy == identity.SystemActorID {
		t.Fatal("created_by must not be SystemActorID")
	}
}

func TestNew_AllowsEmptyDescription(t *testing.T) {
	t.Parallel()
	got, err := connection.New(uuid.Nil, "  ", testDrone, testLink, testGCS, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if got.Description != "" {
		t.Fatalf("description=%q", got.Description)
	}
}

func TestNew_UsesProvidedID(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000c1")
	got, err := connection.New(id, "", testDrone, testLink, testGCS, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != id {
		t.Fatalf("id=%v", got.ID)
	}
}

func TestNew_RejectsNilActor(t *testing.T) {
	t.Parallel()
	_, err := connection.New(uuid.Nil, "", testDrone, testLink, testGCS, uuid.Nil)
	if err != domain.ErrInvalidCreatedBy {
		t.Fatalf("got %v", err)
	}
	if !domain.IsValidation(err) {
		t.Fatalf("want validation: %v", err)
	}
}

func TestNew_RejectsInvalid(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name             string
		desc             string
		drone, link, gcs uuid.UUID
		want             error
	}{
		{"desc_long", strings.Repeat("d", 201), testDrone, testLink, testGCS, domain.ErrInvalidDescription},
		{"desc_control", "bad\x00", testDrone, testLink, testGCS, domain.ErrInvalidDescription},
		{"drone_nil", "", uuid.Nil, testLink, testGCS, domain.ErrInvalidConnection},
		{"link_nil", "", testDrone, uuid.Nil, testGCS, domain.ErrInvalidConnection},
		{"gcs_nil", "", testDrone, testLink, uuid.Nil, domain.ErrInvalidConnection},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := connection.New(uuid.Nil, tc.desc, tc.drone, tc.link, tc.gcs, testActor)
			if err != tc.want {
				t.Fatalf("got %v want %v", err, tc.want)
			}
			if !domain.IsValidation(err) {
				t.Fatalf("want validation: %v", err)
			}
		})
	}
}

func TestUpdate_ReplacesFields(t *testing.T) {
	t.Parallel()
	got, err := connection.New(uuid.Nil, "old", testDrone, testLink, testGCS, testActor)
	if err != nil {
		t.Fatal(err)
	}
	status := got.Status
	other := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	nextDrone := uuid.MustParse("01900000-0000-7000-8000-0000000000d1")
	nextLink := uuid.MustParse("01900000-0000-7000-8000-0000000000d2")
	nextGCS := uuid.MustParse("01900000-0000-7000-8000-0000000000d3")
	if err := got.Update(other, "  next  ", nextDrone, nextLink, nextGCS); err != nil {
		t.Fatal(err)
	}
	if got.Description != "next" {
		t.Fatalf("description=%q", got.Description)
	}
	if got.DroneID != nextDrone || got.DMLinkID != nextLink || got.GCSControllerID != nextGCS {
		t.Fatalf("refs=%+v", got)
	}
	if got.Status != status || got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatalf("status must be unchanged: %+v", got)
	}
	if got.UpdatedBy != other || got.UpdatedAt.Location() != time.UTC {
		t.Fatalf("audit=%+v", got)
	}
}

func TestUpdate_RejectsInvalid(t *testing.T) {
	t.Parallel()
	got, err := connection.New(uuid.Nil, "", testDrone, testLink, testGCS, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Update(testActor, strings.Repeat("d", 201), testDrone, testLink, testGCS); err != domain.ErrInvalidDescription {
		t.Fatalf("got %v", err)
	}
	if err := got.Update(testActor, "", uuid.Nil, testLink, testGCS); err != domain.ErrInvalidConnection {
		t.Fatalf("got %v", err)
	}
	if err := got.Update(uuid.Nil, "ok", testDrone, testLink, testGCS); err != domain.ErrInvalidCreatedBy {
		t.Fatalf("got %v", err)
	}
	if got.Description != "" || got.DroneID != testDrone || got.DMLinkID != testLink || got.GCSControllerID != testGCS {
		t.Fatalf("fields must stay unchanged on error: %+v", got)
	}
}

func TestDeactivate_RejectsSecondCall(t *testing.T) {
	t.Parallel()
	got, err := connection.New(uuid.Nil, "", testDrone, testLink, testGCS, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Deactivate(testActor); err != nil {
		t.Fatal(err)
	}
	if got.Status != connection.StatusInactive || got.DeactivatedAt == nil || got.DeactivatedBy == nil {
		t.Fatalf("deactivated=%+v", got)
	}
	if err := got.Deactivate(testActor); err != domain.ErrConnectionAlreadyInactive {
		t.Fatalf("got %v", err)
	}
}

func TestActivate_RejectsSecondCall(t *testing.T) {
	t.Parallel()
	got, err := connection.New(uuid.Nil, "", testDrone, testLink, testGCS, testActor)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Deactivate(testActor); err != nil {
		t.Fatal(err)
	}
	if err := got.Activate(testActor); err != nil {
		t.Fatal(err)
	}
	if got.Status != connection.StatusActive || got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatalf("activated=%+v", got)
	}
	if err := got.Activate(testActor); err != domain.ErrConnectionAlreadyActive {
		t.Fatalf("got %v", err)
	}
}
