package systemsettings

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"mavlink-device-management-service/internal/domain"
)

const (
	fingerprintLen   = 64
	maxRouterAddress = 512
	maxPEMRunes      = 32 << 10
)

// CAConfig is the ops CA material held in memory as plaintext.
type CAConfig struct {
	Certificate string
	PrivateKey  string
	Fingerprint string
	NotBefore   time.Time
	NotAfter    time.Time
}

// Settings is the singleton system configuration row.
type Settings struct {
	CA            CAConfig
	RouterAddress string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// PublicView is the non-secret slice of the singleton settings row.
type PublicView struct {
	RouterAddress string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// New builds the singleton settings row at seed time.
func New(ca CAConfig, routerAddress string) (Settings, error) {
	norm, err := ca.Normalize()
	if err != nil {
		return Settings{}, err
	}
	addr, err := parseRouterAddress(routerAddress)
	if err != nil {
		return Settings{}, err
	}
	now := time.Now().UTC()
	return Settings{
		CA:            norm,
		RouterAddress: addr,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

// Normalize trims and lowercases CA fields for storage.
func (c CAConfig) Normalize() (CAConfig, error) {
	out := CAConfig{
		Certificate: strings.TrimSpace(c.Certificate),
		PrivateKey:  strings.TrimSpace(c.PrivateKey),
		Fingerprint: strings.ToLower(strings.TrimSpace(c.Fingerprint)),
		NotBefore:   c.NotBefore.UTC(),
		NotAfter:    c.NotAfter.UTC(),
	}
	if err := out.Validate(); err != nil {
		return CAConfig{}, err
	}
	return out, nil
}

// Validate checks CA fields. Certificate and private key must be non-empty PEM text.
func (c CAConfig) Validate() error {
	if c.Certificate == "" || c.PrivateKey == "" {
		return domain.ErrInvalidSystemSettingsCA
	}
	if utf8.RuneCountInString(c.Certificate) > maxPEMRunes || utf8.RuneCountInString(c.PrivateKey) > maxPEMRunes {
		return domain.ErrInvalidSystemSettingsCA
	}
	if len(c.Fingerprint) != fingerprintLen {
		return domain.ErrInvalidSystemSettingsCA
	}
	if _, err := hex.DecodeString(c.Fingerprint); err != nil {
		return domain.ErrInvalidSystemSettingsCA
	}
	if c.NotBefore.IsZero() || c.NotAfter.IsZero() || !c.NotAfter.After(c.NotBefore) {
		return domain.ErrInvalidSystemSettingsCA
	}
	return nil
}

// SealJSON is the plaintext blob sealed into ca_config_enc.
func (c CAConfig) SealJSON() ([]byte, error) {
	norm, err := c.Normalize()
	if err != nil {
		return nil, err
	}
	return json.Marshal(caSeal{
		Certificate: norm.Certificate,
		PrivateKey:  norm.PrivateKey,
		Fingerprint: norm.Fingerprint,
		NotBefore:   norm.NotBefore.Format(time.RFC3339Nano),
		NotAfter:    norm.NotAfter.Format(time.RFC3339Nano),
	})
}

// CAConfigFromSealJSON restores CA material from the decrypted blob.
func CAConfigFromSealJSON(raw []byte) (CAConfig, error) {
	var seal caSeal
	if err := json.Unmarshal(raw, &seal); err != nil {
		return CAConfig{}, domain.ErrInvalidSystemSettingsCA
	}
	notBefore, err := parseSealTime(seal.NotBefore)
	if err != nil {
		return CAConfig{}, domain.ErrInvalidSystemSettingsCA
	}
	notAfter, err := parseSealTime(seal.NotAfter)
	if err != nil {
		return CAConfig{}, domain.ErrInvalidSystemSettingsCA
	}
	return CAConfig{
		Certificate: seal.Certificate,
		PrivateKey:  seal.PrivateKey,
		Fingerprint: seal.Fingerprint,
		NotBefore:   notBefore,
		NotAfter:    notAfter,
	}.Normalize()
}

type caSeal struct {
	Certificate string `json:"certificate"`
	PrivateKey  string `json:"private_key"`
	Fingerprint string `json:"fingerprint"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
}

func parseSealTime(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func parseRouterAddress(raw string) (string, error) {
	addr := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(addr)
	if n < 1 || n > maxRouterAddress || strings.ContainsFunc(addr, unicode.IsControl) {
		return "", domain.ErrInvalidSystemSettingsRouterAddress
	}
	return addr, nil
}
