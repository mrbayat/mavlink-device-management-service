package gcscontroller_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/gcscontroller"
)

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

const (
	testIP   = "192.168.1.10"
	testPort = 14550
)

func TestNew_ActiveController(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	got, err := gcscontroller.New(
		uuid.Nil,
		" ctrl-1 ",
		"  note  ",
		" 192.168.1.10 ",
		testPort,
		gcscontroller.MinIdentifierID,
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
	if got.IdentifierID != gcscontroller.MinIdentifierID || got.Status != gcscontroller.StatusActive {
		t.Fatalf("got=%+v", got)
	}
	if got.DisplayName != "ctrl-1" || got.Description != "note" {
		t.Fatalf("names=%+v", got)
	}
	if got.IP != testIP || got.Port != testPort {
		t.Fatalf("listen=%s:%d", got.IP, got.Port)
	}
	if got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatal("active controller must have empty deactivation fields")
	}
	if got.CreatedBy != testActor || got.UpdatedBy != testActor {
		t.Fatalf("actors=%+v", got)
	}
	if gcscontroller.CounterType != "GCS_CONTROLLER" {
		t.Fatalf("counter type=%s", gcscontroller.CounterType)
	}
}

func TestNew_NormalizesIPv6(t *testing.T) {
	t.Parallel()
	got := mustNewWithListen(t, "2001:db8::1", 5760)
	if got.IP != "2001:db8::1" || got.Port != 5760 {
		t.Fatalf("listen=%s:%d", got.IP, got.Port)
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
	cert, key, err := gcscontroller.MaterialFromSealJSON(raw)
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
			_, err := gcscontroller.New(uuid.Nil, "n", "", testIP, testPort, gcscontroller.MinIdentifierID, cert, key, fp, nb, na, uuid.Nil)
			return err
		}, domain.ErrInvalidCreatedBy},
		{"identifier_low", func() error {
			_, err := gcscontroller.New(uuid.Nil, "n", "", testIP, testPort, 0, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidGCSControllerIdentifier},
		{"name_empty", func() error {
			_, err := gcscontroller.New(uuid.Nil, "  ", "", testIP, testPort, gcscontroller.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidDisplayName},
		{"name_long", func() error {
			_, err := gcscontroller.New(uuid.Nil, strings.Repeat("n", 51), "", testIP, testPort, gcscontroller.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidDisplayName},
		{"desc_long", func() error {
			_, err := gcscontroller.New(uuid.Nil, "n", strings.Repeat("d", 501), testIP, testPort, gcscontroller.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidDescription},
		{"ip_empty", func() error {
			_, err := gcscontroller.New(uuid.Nil, "n", "", "  ", testPort, gcscontroller.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidGCSControllerIP},
		{"ip_hostname", func() error {
			_, err := gcscontroller.New(uuid.Nil, "n", "", "localhost", testPort, gcscontroller.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidGCSControllerIP},
		{"ip_garbage", func() error {
			_, err := gcscontroller.New(uuid.Nil, "n", "", "999.1.1.1", testPort, gcscontroller.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidGCSControllerIP},
		{"port_zero", func() error {
			_, err := gcscontroller.New(uuid.Nil, "n", "", testIP, 0, gcscontroller.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidGCSControllerPort},
		{"port_high", func() error {
			_, err := gcscontroller.New(uuid.Nil, "n", "", testIP, 65536, gcscontroller.MinIdentifierID, cert, key, fp, nb, na, testActor)
			return err
		}, domain.ErrInvalidGCSControllerPort},
		{"bad_fingerprint", func() error {
			_, err := gcscontroller.New(uuid.Nil, "n", "", testIP, testPort, gcscontroller.MinIdentifierID, cert, key, "not-hex", nb, na, testActor)
			return err
		}, domain.ErrInvalidGCSController},
		{"bad_validity", func() error {
			_, err := gcscontroller.New(uuid.Nil, "n", "", testIP, testPort, gcscontroller.MinIdentifierID, cert, key, fp, na, nb, testActor)
			return err
		}, domain.ErrInvalidGCSController},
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

func TestUpdate_ReplacesNamesAndListen(t *testing.T) {
	t.Parallel()
	got := mustNew(t)
	other := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	if err := got.Update(other, " ctrl-2 ", "  next  ", "10.0.0.5", 5760); err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "ctrl-2" || got.Description != "next" || got.UpdatedBy != other {
		t.Fatalf("got=%+v", got)
	}
	if got.IP != "10.0.0.5" || got.Port != 5760 {
		t.Fatalf("listen=%s:%d", got.IP, got.Port)
	}
	if got.Status != gcscontroller.StatusActive || got.IdentifierID != gcscontroller.MinIdentifierID {
		t.Fatalf("immutable=%+v", got)
	}
}

func TestDeactivateActivate_Lifecycle(t *testing.T) {
	t.Parallel()
	got := mustNew(t)
	if err := got.Deactivate(testActor); err != nil {
		t.Fatal(err)
	}
	if got.Status != gcscontroller.StatusInactive || got.DeactivatedAt == nil || got.DeactivatedBy == nil {
		t.Fatalf("inactive=%+v", got)
	}
	if err := got.Deactivate(testActor); err != domain.ErrGCSControllerAlreadyInactive {
		t.Fatalf("got %v", err)
	}
	if err := got.Activate(testActor); err != nil {
		t.Fatal(err)
	}
	if got.Status != gcscontroller.StatusActive || got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatalf("active=%+v", got)
	}
	if err := got.Activate(testActor); err != domain.ErrGCSControllerAlreadyActive {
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
	if err := got.Delete(testActor); err != domain.ErrGCSControllerNotFound {
		t.Fatalf("got %v", err)
	}
	if err := got.Activate(testActor); err != domain.ErrGCSControllerNotFound {
		t.Fatalf("activate got %v", err)
	}
}

func mustNew(t *testing.T) gcscontroller.Controller {
	t.Helper()
	return mustNewWithListen(t, testIP, testPort)
}

func mustNewWithListen(t *testing.T, ip string, port int) gcscontroller.Controller {
	t.Helper()
	now := time.Now().UTC()
	got, err := gcscontroller.New(
		uuid.Nil,
		"ctrl-1",
		"",
		ip,
		port,
		gcscontroller.MinIdentifierID,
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
