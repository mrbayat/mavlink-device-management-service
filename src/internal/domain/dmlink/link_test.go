package dmlink_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/dmlink"
)

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

var testClientLink = dmlink.ClientLink{Mode: "serial", Device: "/dev/ttyACM0", Baud: 115200}

func TestNew_ActiveLink(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	got, err := dmlink.New(
		uuid.Nil,
		" link-1 ",
		"  note  ",
		testClientLink,
		dmlink.MinIdentifierID,
		"-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----",
		"-----BEGIN PRIVATE KEY-----\nMIGH\n-----END PRIVATE KEY-----",
		strings.Repeat("ab", 32),
		now.Add(-time.Minute),
		now.AddDate(1, 0, 0),
		testActor,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.ID.Version() != 7 {
		t.Fatalf("id=%v", got.ID)
	}
	if got.IdentifierID != dmlink.MinIdentifierID || got.Status != dmlink.StatusActive {
		t.Fatalf("got=%+v", got)
	}
	if got.DisplayName != "link-1" || got.Description != "note" {
		t.Fatalf("names=%+v", got)
	}
	if got.ClientLink != testClientLink {
		t.Fatalf("clientLink=%+v want=%+v", got.ClientLink, testClientLink)
	}
	if got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatal("active link must have empty deactivation fields")
	}
	if got.CreatedBy != testActor || got.UpdatedBy != testActor {
		t.Fatalf("actors=%+v", got)
	}
	if dmlink.CounterType != "DM_LINK" {
		t.Fatalf("counter type=%s", dmlink.CounterType)
	}
}

func TestClientLink_RejectsInvalid(t *testing.T) {
	t.Parallel()
	cases := []dmlink.ClientLink{
		{Mode: "", Device: "/dev/ttyACM0", Baud: 115200},
		{Mode: "serial", Device: "", Baud: 115200},
		{Mode: "serial", Device: "/dev/ttyACM0", Baud: 0},
		{Mode: "serial", Device: "/dev/ttyACM0", Baud: 5_000_000},
	}
	for _, cfg := range cases {
		if _, err := cfg.Normalize(); err != domain.ErrInvalidDMLinkClientLink {
			t.Fatalf("cfg=%+v got %v", cfg, err)
		}
	}
}

func TestNew_RoundTripMaterialSeal(t *testing.T) {
	t.Parallel()
	got := mustNew(t)
	raw, err := got.MaterialSealJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "PRIVATE KEY") || strings.Contains(string(raw), "fingerprint") {
		t.Fatalf("seal=%s", raw)
	}
	cert, key, err := dmlink.MaterialFromSealJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if cert != got.Certificate || key != got.PrivateKey {
		t.Fatalf("cert=%q key=%q", cert, key)
	}
}

func TestNew_RejectsInvalid(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	cert := "-----BEGIN CERTIFICATE-----\nx\n-----END CERTIFICATE-----"
	key := "-----BEGIN PRIVATE KEY-----\nx\n-----END PRIVATE KEY-----"
	fp := strings.Repeat("ab", 32)
	nb, na := now.Add(-time.Minute), now.AddDate(1, 0, 0)

	cases := []struct {
		name string
		fn   func() error
		want error
	}{
		{"nil_actor", func() error {
			_, err := dmlink.New(uuid.Nil, "n", "", testClientLink, dmlink.MinIdentifierID, cert, key, fp, nb, na, uuid.Nil)
			return err
		}, domain.ErrInvalidCreatedBy},
		{"identifier_low", func() error {
			_, err := dmlink.New(uuid.Nil, "n", "", testClientLink, 999, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidDMLinkIdentifier},
		{"name_empty", func() error {
			_, err := dmlink.New(uuid.Nil, "  ", "", testClientLink, dmlink.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidDisplayName},
		{"name_long", func() error {
			_, err := dmlink.New(uuid.Nil, strings.Repeat("n", 51), "", testClientLink, dmlink.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidDisplayName},
		{"desc_long", func() error {
			_, err := dmlink.New(uuid.Nil, "n", strings.Repeat("d", 501), testClientLink, dmlink.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidDescription},
		{"bad_fingerprint", func() error {
			_, err := dmlink.New(uuid.Nil, "n", "", testClientLink, dmlink.MinIdentifierID, cert, key, "not-hex", nb, na, testActor)
			return err
		}, domain.ErrInvalidDMLink},
		{"bad_validity", func() error {
			_, err := dmlink.New(uuid.Nil, "n", "", testClientLink, dmlink.MinIdentifierID, cert, key, fp, na, nb, testActor)
			return err
		}, domain.ErrInvalidDMLink},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.fn()
			if err != tc.want {
				t.Fatalf("got %v want %v", err, tc.want)
			}
			if !domain.IsValidation(err) {
				t.Fatalf("want validation: %v", err)
			}
		})
	}
}

func TestUpdate_ReplacesNames(t *testing.T) {
	t.Parallel()
	got := mustNew(t)
	other := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	if err := got.Update(other, " link-2 ", "  next  "); err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "link-2" || got.Description != "next" || got.UpdatedBy != other {
		t.Fatalf("got=%+v", got)
	}
	if got.Status != dmlink.StatusActive || got.IdentifierID != dmlink.MinIdentifierID {
		t.Fatalf("immutable=%+v", got)
	}
}

func TestDeactivateActivate_Lifecycle(t *testing.T) {
	t.Parallel()
	got := mustNew(t)
	if err := got.Deactivate(testActor); err != nil {
		t.Fatal(err)
	}
	if got.Status != dmlink.StatusInactive || got.DeactivatedAt == nil || got.DeactivatedBy == nil {
		t.Fatalf("inactive=%+v", got)
	}
	if err := got.Deactivate(testActor); err != domain.ErrDMLinkAlreadyInactive {
		t.Fatalf("got %v", err)
	}
	if err := got.Activate(testActor); err != nil {
		t.Fatal(err)
	}
	if got.Status != dmlink.StatusActive || got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatalf("active=%+v", got)
	}
	if err := got.Activate(testActor); err != domain.ErrDMLinkAlreadyActive {
		t.Fatalf("got %v", err)
	}
}

func TestDelete_SoftDeletes(t *testing.T) {
	t.Parallel()
	got := mustNew(t)
	status := got.Status
	if err := got.Delete(testActor); err != nil {
		t.Fatal(err)
	}
	if got.DeletedAt == nil || got.DeletedBy == nil || *got.DeletedBy != testActor {
		t.Fatalf("deleted=%+v", got)
	}
	if got.Status != status {
		t.Fatalf("status changed=%+v", got)
	}
	if err := got.Delete(testActor); err != domain.ErrDMLinkNotFound {
		t.Fatalf("got %v", err)
	}
	if err := got.Activate(testActor); err != domain.ErrDMLinkNotFound {
		t.Fatalf("activate got %v", err)
	}
}

func mustNew(t *testing.T) dmlink.Link {
	t.Helper()
	now := time.Now().UTC()
	got, err := dmlink.New(
		uuid.Nil,
		"link-1",
		"",
		testClientLink,
		dmlink.MinIdentifierID,
		"-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----",
		"-----BEGIN PRIVATE KEY-----\nMIGH\n-----END PRIVATE KEY-----",
		strings.Repeat("ab", 32),
		now.Add(-time.Minute),
		now.AddDate(1, 0, 0),
		testActor,
	)
	if err != nil {
		t.Fatal(err)
	}
	return got
}
