package identitycertificate_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/identitycertificate"
)

func TestNew_RoundTripMaterialSeal(t *testing.T) {
	t.Parallel()
	identityID := uuid.MustParse("0193b000-0000-7000-8000-000000000001")
	now := time.Now().UTC()
	got, err := identitycertificate.New(
		identityID,
		"-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----",
		"-----BEGIN PRIVATE KEY-----\nMIGH\n-----END PRIVATE KEY-----",
		strings.Repeat("ab", 32),
		now.Add(-time.Minute),
		now.AddDate(1, 0, 0),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.IdentityID != identityID {
		t.Fatalf("got=%+v", got)
	}
	raw, err := got.MaterialSealJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "PRIVATE KEY") || strings.Contains(string(raw), "fingerprint") {
		t.Fatalf("seal=%s", raw)
	}
	cert, key, err := identitycertificate.MaterialFromSealJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if cert != got.Certificate || key != got.PrivateKey {
		t.Fatalf("cert=%q key=%q", cert, key)
	}
}

func TestNew_RejectsNilIdentity(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	_, err := identitycertificate.New(
		uuid.Nil,
		"-----BEGIN CERTIFICATE-----\nx\n-----END CERTIFICATE-----",
		"-----BEGIN PRIVATE KEY-----\nx\n-----END PRIVATE KEY-----",
		strings.Repeat("ab", 32),
		now.Add(-time.Minute),
		now.AddDate(1, 0, 0),
	)
	if err != domain.ErrInvalidIdentityCertificateIdentity {
		t.Fatalf("got %v", err)
	}
}

func TestNew_RejectsBadFingerprint(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	_, err := identitycertificate.New(
		uuid.MustParse("0193b000-0000-7000-8000-000000000001"),
		"-----BEGIN CERTIFICATE-----\nx\n-----END CERTIFICATE-----",
		"-----BEGIN PRIVATE KEY-----\nx\n-----END PRIVATE KEY-----",
		"not-hex",
		now.Add(-time.Minute),
		now.AddDate(1, 0, 0),
	)
	if err != domain.ErrInvalidIdentityCertificate {
		t.Fatalf("got %v", err)
	}
}
