package identity_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/identity"
)

const validFP = "311167ae99fb06e79c06ebd255811de17a698bad60993e2dacbfe1cfb7ac5b40"

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func TestIsValidation(t *testing.T) {
	t.Parallel()
	if !domain.IsValidation(domain.ErrInvalidRole) {
		t.Fatal("invalid role should be validation")
	}
	if domain.IsValidation(domain.ErrAlreadyInactive) || domain.IsValidation(domain.ErrAlreadyActive) || domain.IsValidation(domain.ErrIdentityNotFound) || domain.IsValidation(domain.ErrFingerprintConflict) {
		t.Fatal("already-inactive, already-active, not-found, and conflict are not validation")
	}
}

func TestNew_ActiveIdentity(t *testing.T) {
	t.Parallel()
	got, err := identity.New(identity.RoleDevice, "device-a", "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.ID.Version() != 7 {
		t.Fatalf("id version: %v", got.ID)
	}
	if got.Role != identity.RoleDevice || got.Status != identity.StatusActive {
		t.Fatalf("role/status: %+v", got)
	}
	if got.Fingerprint != "" {
		t.Fatalf("fingerprint: %q", got.Fingerprint)
	}
	if got.DisplayName != "device-a" || got.Description != "" {
		t.Fatalf("names: %+v", got)
	}
	if !got.CreatedAt.Equal(got.UpdatedAt) || got.CreatedAt.Location() != time.UTC {
		t.Fatalf("timestamps: created=%v updated=%v loc=%v", got.CreatedAt, got.UpdatedAt, got.CreatedAt.Location())
	}
	if got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatal("active identity must have empty deactivation fields")
	}
	if got.CreatedBy != testActor || got.UpdatedBy != testActor {
		t.Fatalf("actors: created=%s updated=%s", got.CreatedBy, got.UpdatedBy)
	}
	if got.CreatedBy == identity.SystemActorID {
		t.Fatal("created_by must not be SystemActorID")
	}
}

func TestNew_RejectsNilActor(t *testing.T) {
	t.Parallel()
	_, err := identity.New(identity.RoleDevice, "device-a", "", uuid.Nil)
	if err != domain.ErrInvalidCreatedBy {
		t.Fatalf("got %v", err)
	}
	if !domain.IsValidation(err) {
		t.Fatalf("want validation: %v", err)
	}
}

func TestNew_TrimsNames(t *testing.T) {
	t.Parallel()
	got, err := identity.New(identity.RoleGCS, " gcs-a ", "  note  ", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "gcs-a" || got.Description != "note" {
		t.Fatalf("trim: name=%q desc=%q", got.DisplayName, got.Description)
	}
}

func TestSetFingerprint_NormalizesAndReplaces(t *testing.T) {
	t.Parallel()
	got, err := identity.New(identity.RoleDevice, "device-a", "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.SetFingerprint(testActor, strings.ToUpper(validFP)); err != nil {
		t.Fatal(err)
	}
	if got.Fingerprint != validFP {
		t.Fatalf("got %q", got.Fingerprint)
	}
	other := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	later := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	if err := got.SetFingerprint(later, other); err != nil {
		t.Fatal(err)
	}
	if got.Fingerprint != other || got.UpdatedBy != later {
		t.Fatalf("replaced: %+v", got)
	}
}

func TestNew_RejectsInvalid(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		role    identity.Role
		display string
		desc    string
		want    error
	}{
		{"role", "device", "n", "", domain.ErrInvalidRole},
		{"name_empty", identity.RoleDevice, "  ", "", domain.ErrInvalidDisplayName},
		{"name_long", identity.RoleDevice, strings.Repeat("n", 129), "", domain.ErrInvalidDisplayName},
		{"name_control", identity.RoleDevice, "bad\nname", "", domain.ErrInvalidDisplayName},
		{"desc_long", identity.RoleDevice, "n", strings.Repeat("d", 513), domain.ErrInvalidDescription},
		{"desc_control", identity.RoleDevice, "n", "bad\x00", domain.ErrInvalidDescription},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := identity.New(tc.role, tc.display, tc.desc, testActor)
			if err != tc.want {
				t.Fatalf("got %v want %v", err, tc.want)
			}
			if !domain.IsValidation(err) {
				t.Fatalf("want validation: %v", err)
			}
		})
	}
}

func TestSetFingerprint_RejectsInvalid(t *testing.T) {
	t.Parallel()
	colonFP := "31:11:67:ae:99:fb:06:e7:9c:06:eb:d2:55:81:1d:e1:7a:69:8b:ad:60:99:3e:2d:ac:bf:e1:cf:b7:ac:5b:40"
	cases := []struct {
		name  string
		actor uuid.UUID
		fp    string
		want  error
	}{
		{"short", testActor, "abc", domain.ErrInvalidFingerprint},
		{"colon", testActor, colonFP, domain.ErrInvalidFingerprint},
		{"nonhex", testActor, validFP[:63] + "z", domain.ErrInvalidFingerprint},
		{"nil_actor", uuid.Nil, validFP, domain.ErrInvalidCreatedBy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			id, err := identity.New(identity.RoleDevice, "device-a", "", testActor)
			if err != nil {
				t.Fatal(err)
			}
			if err := id.SetFingerprint(tc.actor, tc.fp); err != tc.want {
				t.Fatalf("got %v want %v", err, tc.want)
			}
		})
	}
}

func TestDeactivate_RejectsSecondCall(t *testing.T) {
	t.Parallel()
	id, err := identity.New(identity.RoleDevice, "device-a", "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if err := id.Deactivate(testActor); err != nil {
		t.Fatal(err)
	}
	if id.Status != identity.StatusInactive || id.DeactivatedAt == nil || id.DeactivatedBy == nil {
		t.Fatalf("inactive fields: %+v", id)
	}
	if *id.DeactivatedBy != testActor || id.UpdatedBy != testActor {
		t.Fatalf("actors after deactivate: %+v", id)
	}
	if !id.UpdatedAt.Equal(*id.DeactivatedAt) {
		t.Fatalf("updated=%v deactivated=%v", id.UpdatedAt, *id.DeactivatedAt)
	}
	if err := id.Deactivate(testActor); err != domain.ErrAlreadyInactive {
		t.Fatalf("got %v", err)
	}
}

func TestActivate_ActiveIdentity(t *testing.T) {
	t.Parallel()
	id, err := identity.New(identity.RoleDevice, "device-a", "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if err := id.Activate(testActor); err != domain.ErrAlreadyActive {
		t.Fatalf("got %v", err)
	}
	if err := id.Deactivate(testActor); err != nil {
		t.Fatal(err)
	}
	other := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	if err := id.Activate(other); err != nil {
		t.Fatal(err)
	}
	if id.Status != identity.StatusActive || id.DeactivatedAt != nil || id.DeactivatedBy != nil {
		t.Fatalf("active fields: %+v", id)
	}
	if id.UpdatedBy != other || id.UpdatedAt.Location() != time.UTC {
		t.Fatalf("updated=%v by=%s", id.UpdatedAt, id.UpdatedBy)
	}
	if err := id.Activate(other); err != domain.ErrAlreadyActive {
		t.Fatalf("got %v", err)
	}
}

func TestNew_UsesUTC(t *testing.T) {
	t.Parallel()
	got, err := identity.New(identity.RoleDevice, "device-a", "", testActor)
	if err != nil {
		t.Fatal(err)
	}
	if got.CreatedAt.Location() != time.UTC {
		t.Fatalf("created at not UTC: %v", got.CreatedAt.Location())
	}
}
