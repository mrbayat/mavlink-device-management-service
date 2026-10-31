package systemsettings_test

import (
	"strings"
	"testing"
	"time"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/systemsettings"
)

func TestNew_RoundTripSeal(t *testing.T) {
	t.Parallel()
	ca := validCA()
	got, err := systemsettings.New(ca, "router.example:5760")
	if err != nil {
		t.Fatal(err)
	}
	if got.RouterAddress != "router.example:5760" {
		t.Fatalf("router=%q", got.RouterAddress)
	}
	raw, err := got.CA.SealJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "PRIVATE KEY") {
		t.Fatalf("seal missing key material: %s", raw)
	}
	restored, err := systemsettings.CAConfigFromSealJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	want, err := ca.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if restored.Certificate != want.Certificate || restored.PrivateKey != want.PrivateKey || restored.Fingerprint != want.Fingerprint {
		t.Fatalf("restored=%+v want=%+v", restored, want)
	}
	if !restored.NotBefore.Equal(want.NotBefore) || !restored.NotAfter.Equal(want.NotAfter) {
		t.Fatalf("times restored=%v/%v want=%v/%v", restored.NotBefore, restored.NotAfter, want.NotBefore, want.NotAfter)
	}
}

func TestNew_RejectsEmptyRouter(t *testing.T) {
	t.Parallel()
	if _, err := systemsettings.New(validCA(), "  "); err != domain.ErrInvalidSystemSettingsRouterAddress {
		t.Fatalf("got %v", err)
	}
}

func TestCAConfig_RejectsBadFingerprint(t *testing.T) {
	t.Parallel()
	ca := validCA()
	ca.Fingerprint = "not-hex"
	if _, err := ca.Normalize(); err != domain.ErrInvalidSystemSettingsCA {
		t.Fatalf("got %v", err)
	}
}

func validCA() systemsettings.CAConfig {
	now := time.Now().UTC()
	return systemsettings.CAConfig{
		Certificate: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n",
		PrivateKey:  "-----BEGIN PRIVATE KEY-----\nMIGH\n-----END PRIVATE KEY-----\n",
		Fingerprint: strings.Repeat("ab", 32),
		NotBefore:   now.Add(-time.Minute),
		NotAfter:    now.AddDate(1, 0, 0),
	}
}
