package identitycertificate

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

const (
	fingerprintLen = 64
	maxPEMRunes    = 32 << 10
)

// Certificate is one client certificate bound to a single identity.
// Certificate and PrivateKey are held in memory as plaintext; persistence
// stores them sealed in material_enc.
type Certificate struct {
	ID          uuid.UUID
	IdentityID  uuid.UUID
	Certificate string
	PrivateKey  string
	Fingerprint string
	NotBefore   time.Time
	NotAfter    time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// New builds a certificate row with a UUIDv7 id.
func New(identityID uuid.UUID, certificate, privateKey, fingerprint string, notBefore, notAfter time.Time) (Certificate, error) {
	if identityID == uuid.Nil {
		return Certificate{}, domain.ErrInvalidIdentityCertificateIdentity
	}
	cert := strings.TrimSpace(certificate)
	key := strings.TrimSpace(privateKey)
	fp := strings.ToLower(strings.TrimSpace(fingerprint))
	if err := validateMaterial(cert, key, fp, notBefore, notAfter); err != nil {
		return Certificate{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Certificate{}, err
	}
	now := time.Now().UTC()
	return Certificate{
		ID:          id,
		IdentityID:  identityID,
		Certificate: cert,
		PrivateKey:  key,
		Fingerprint: fp,
		NotBefore:   notBefore.UTC(),
		NotAfter:    notAfter.UTC(),
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// MaterialSealJSON is the plaintext blob sealed into material_enc.
// Only certificate and private_key are sealed; fingerprint and validity stay plaintext columns.
func (c Certificate) MaterialSealJSON() ([]byte, error) {
	if err := validateMaterial(c.Certificate, c.PrivateKey, c.Fingerprint, c.NotBefore, c.NotAfter); err != nil {
		return nil, err
	}
	return json.Marshal(materialSeal{
		Certificate: c.Certificate,
		PrivateKey:  c.PrivateKey,
	})
}

// MaterialFromSealJSON restores certificate and private key from the decrypted blob.
func MaterialFromSealJSON(raw []byte) (certificate, privateKey string, err error) {
	var seal materialSeal
	if err := json.Unmarshal(raw, &seal); err != nil {
		return "", "", domain.ErrInvalidIdentityCertificate
	}
	cert := strings.TrimSpace(seal.Certificate)
	key := strings.TrimSpace(seal.PrivateKey)
	if cert == "" || key == "" {
		return "", "", domain.ErrInvalidIdentityCertificate
	}
	if utf8.RuneCountInString(cert) > maxPEMRunes || utf8.RuneCountInString(key) > maxPEMRunes {
		return "", "", domain.ErrInvalidIdentityCertificate
	}
	return cert, key, nil
}

type materialSeal struct {
	Certificate string `json:"certificate"`
	PrivateKey  string `json:"private_key"`
}

func validateMaterial(cert, key, fingerprint string, notBefore, notAfter time.Time) error {
	if cert == "" || key == "" {
		return domain.ErrInvalidIdentityCertificate
	}
	if utf8.RuneCountInString(cert) > maxPEMRunes || utf8.RuneCountInString(key) > maxPEMRunes {
		return domain.ErrInvalidIdentityCertificate
	}
	if len(fingerprint) != fingerprintLen {
		return domain.ErrInvalidIdentityCertificate
	}
	if _, err := hex.DecodeString(fingerprint); err != nil {
		return domain.ErrInvalidIdentityCertificate
	}
	if notBefore.IsZero() || notAfter.IsZero() || !notAfter.After(notBefore) {
		return domain.ErrInvalidIdentityCertificate
	}
	return nil
}
