package drone_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/drone"
	"mavlink-device-management-service/internal/domain/dronetype"
	"mavlink-device-management-service/internal/domain/identity"
)

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func TestNew_ActiveDrone(t *testing.T) {
	t.Parallel()
	got, err := drone.New("alpha-1", dronetype.NameVTOL, "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.ID.Version() != 7 {
		t.Fatalf("id version: %v", got.ID)
	}
	if got.Type != dronetype.NameVTOL || got.Status != drone.StatusActive {
		t.Fatalf("type/status: %+v", got)
	}
	if got.DisplayName != "alpha-1" || got.Description != "" {
		t.Fatalf("names: %+v", got)
	}
	if !got.CreatedAt.Equal(got.UpdatedAt) || got.CreatedAt.Location() != time.UTC {
		t.Fatalf("timestamps: created=%v updated=%v", got.CreatedAt, got.UpdatedAt)
	}
	if got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatal("active drone must have empty deactivation fields")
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
	_, err := drone.New("alpha-1", dronetype.NameVTOL, "", uuid.Nil)
	if err != domain.ErrInvalidCreatedBy {
		t.Fatalf("got %v", err)
	}
	if !domain.IsValidation(err) {
		t.Fatalf("want validation: %v", err)
	}
}

func TestNew_TrimsNames(t *testing.T) {
	t.Parallel()
	got, err := drone.New(" alpha-1 ", "  "+dronetype.NameFixedWing+"  ", "  note  ", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "alpha-1" || got.Type != dronetype.NameFixedWing || got.Description != "note" {
		t.Fatalf("trim: %+v", got)
	}
}

func TestNew_RejectsInvalid(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		display string
		typ     string
		desc    string
		want    error
	}{
		{"name_empty", "  ", dronetype.NameVTOL, "", domain.ErrInvalidDisplayName},
		{"name_long", strings.Repeat("n", 51), dronetype.NameVTOL, "", domain.ErrInvalidDisplayName},
		{"name_control", "bad\nname", dronetype.NameVTOL, "", domain.ErrInvalidDisplayName},
		{"type_empty", "n", "  ", "", domain.ErrInvalidDroneType},
		{"type_control", "n", "bad\x00", "", domain.ErrInvalidDroneType},
		{"desc_long", "n", dronetype.NameVTOL, strings.Repeat("d", 501), domain.ErrInvalidDescription},
		{"desc_control", "n", dronetype.NameVTOL, "bad\x00", domain.ErrInvalidDescription},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := drone.New(tc.display, tc.typ, tc.desc, testActor)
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
	d, err := drone.New("alpha-1", dronetype.NameVTOL, "old", testActor)
	if err != nil {
		t.Fatal(err)
	}
	status := d.Status
	other := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	if err := d.Update(other, " beta-2 ", "  "+dronetype.NameFixedWing+"  ", "  note  "); err != nil {
		t.Fatal(err)
	}
	if d.DisplayName != "beta-2" || d.Type != dronetype.NameFixedWing || d.Description != "note" {
		t.Fatalf("fields=%+v", d)
	}
	if d.Status != status || d.DeactivatedAt != nil || d.DeactivatedBy != nil {
		t.Fatalf("status must be unchanged: %+v", d)
	}
	if d.UpdatedBy != other || d.UpdatedAt.Location() != time.UTC {
		t.Fatalf("audit=%+v", d)
	}
}

func TestUpdate_RejectsInvalid(t *testing.T) {
	t.Parallel()
	d, err := drone.New("alpha-1", dronetype.NameVTOL, "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Update(testActor, strings.Repeat("n", 51), dronetype.NameVTOL, ""); err != domain.ErrInvalidDisplayName {
		t.Fatalf("got %v", err)
	}
	if err := d.Update(testActor, "alpha-1", "  ", ""); err != domain.ErrInvalidDroneType {
		t.Fatalf("got %v", err)
	}
	if err := d.Update(testActor, "alpha-1", dronetype.NameVTOL, strings.Repeat("d", 501)); err != domain.ErrInvalidDescription {
		t.Fatalf("got %v", err)
	}
	if d.DisplayName != "alpha-1" || d.Type != dronetype.NameVTOL || d.Description != "" {
		t.Fatalf("fields must stay unchanged on error: %+v", d)
	}
}

func TestDeactivate_RejectsSecondCall(t *testing.T) {
	t.Parallel()
	d, err := drone.New("alpha-1", dronetype.NameMultirotor, "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Deactivate(testActor); err != nil {
		t.Fatal(err)
	}
	if d.Status != drone.StatusInactive || d.DeactivatedAt == nil || d.DeactivatedBy == nil {
		t.Fatalf("inactive fields: %+v", d)
	}
	if *d.DeactivatedBy != testActor || d.UpdatedBy != testActor {
		t.Fatalf("actors after deactivate: %+v", d)
	}
	if !d.UpdatedAt.Equal(*d.DeactivatedAt) {
		t.Fatalf("updated=%v deactivated=%v", d.UpdatedAt, *d.DeactivatedAt)
	}
	if err := d.Deactivate(testActor); err != domain.ErrDroneAlreadyInactive {
		t.Fatalf("got %v", err)
	}
}

func TestActivate_ActiveDrone(t *testing.T) {
	t.Parallel()
	d, err := drone.New("alpha-1", dronetype.NameVTOL, "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Activate(testActor); err != domain.ErrDroneAlreadyActive {
		t.Fatalf("got %v", err)
	}
	if err := d.Deactivate(testActor); err != nil {
		t.Fatal(err)
	}
	other := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	if err := d.Activate(other); err != nil {
		t.Fatal(err)
	}
	if d.Status != drone.StatusActive || d.DeactivatedAt != nil || d.DeactivatedBy != nil {
		t.Fatalf("active fields: %+v", d)
	}
	if d.UpdatedBy != other || d.UpdatedAt.Location() != time.UTC {
		t.Fatalf("updated=%v by=%s", d.UpdatedAt, d.UpdatedBy)
	}
	if err := d.Activate(other); err != domain.ErrDroneAlreadyActive {
		t.Fatalf("got %v", err)
	}
}

func TestDelete_SoftDeletes(t *testing.T) {
	t.Parallel()
	d, err := drone.New("alpha-1", dronetype.NameVTOL, "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	status := d.Status
	if err := d.Delete(testActor); err != nil {
		t.Fatal(err)
	}
	if d.DeletedAt == nil || d.DeletedBy == nil || *d.DeletedBy != testActor {
		t.Fatalf("deleted=%+v", d)
	}
	if d.Status != status {
		t.Fatalf("status changed=%+v", d)
	}
	if err := d.Delete(testActor); err != domain.ErrDroneNotFound {
		t.Fatalf("got %v", err)
	}
	if err := d.Activate(testActor); err != domain.ErrDroneNotFound {
		t.Fatalf("activate got %v", err)
	}
}
