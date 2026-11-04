package systemsettings

import (
	"encoding/hex"
	"encoding/json"
	"strconv"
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

// ServerConfig is the router server certificate held in memory as plaintext.
// DNS matches router_address (same value used for IssueServer).
type ServerConfig struct {
	Certificate string
	PrivateKey  string
	Fingerprint string
	NotBefore   time.Time
	NotAfter    time.Time
	DNS         string
}

// Settings is the singleton system configuration row.
type Settings struct {
	CA            CAConfig
	Server        ServerConfig
	RouterAddress string
	RouterPort    string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Record is the persisted singleton row, including sealed blobs.
type Record struct {
	CAConfigEnc     []byte
	ServerConfigEnc []byte
	EncKeyID        string
	RouterAddress   string
	RouterPort      string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// PublicCAView is the non-secret slice of the sealed CA config.
type PublicCAView struct {
	Fingerprint string
	NotBefore   time.Time
	NotAfter    time.Time
}

// PublicServerView is the non-secret slice of the sealed server config.
type PublicServerView struct {
	Fingerprint string
	NotBefore   time.Time
	NotAfter    time.Time
	DNS         string
}

// PublicView is the non-secret API view of the singleton settings row.
type PublicView struct {
	RouterAddress string
	RouterPort    string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	CA            PublicCAView
	Server        PublicServerView
}

// Public returns the non-secret CA metadata.
func (c CAConfig) Public() PublicCAView {
	return PublicCAView{
		Fingerprint: c.Fingerprint,
		NotBefore:   c.NotBefore,
		NotAfter:    c.NotAfter,
	}
}

// Public returns the non-secret server cert metadata.
func (c ServerConfig) Public() PublicServerView {
	return PublicServerView{
		Fingerprint: c.Fingerprint,
		NotBefore:   c.NotBefore,
		NotAfter:    c.NotAfter,
		DNS:         c.DNS,
	}
}

// NewPublicView builds the API view from a persisted row and opened configs.
func NewPublicView(rec Record, ca CAConfig, server ServerConfig) PublicView {
	return PublicView{
		RouterAddress: rec.RouterAddress,
		RouterPort:    rec.RouterPort,
		CreatedAt:     rec.CreatedAt,
		UpdatedAt:     rec.UpdatedAt,
		CA:            ca.Public(),
		Server:        server.Public(),
	}
}

// New builds the singleton settings row at seed time.
func New(ca CAConfig, server ServerConfig, routerAddress, routerPort string) (Settings, error) {
	norm, err := ca.Normalize()
	if err != nil {
		return Settings{}, err
	}
	addr, err := parseRouterAddress(routerAddress)
	if err != nil {
		return Settings{}, err
	}
	port, err := parseRouterPort(routerPort)
	if err != nil {
		return Settings{}, err
	}
	srv, err := server.Normalize()
	if err != nil {
		return Settings{}, err
	}
	if srv.DNS != addr {
		return Settings{}, domain.ErrInvalidSystemSettingsServer
	}
	now := time.Now().UTC()
	return Settings{
		CA:            norm,
		Server:        srv,
		RouterAddress: addr,
		RouterPort:    port,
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
	return validateCertMaterial(c.Certificate, c.PrivateKey, c.Fingerprint, c.NotBefore, c.NotAfter, domain.ErrInvalidSystemSettingsCA)
}

// SealJSON is the plaintext blob sealed into ca_config_enc.
func (c CAConfig) SealJSON() ([]byte, error) {
	norm, err := c.Normalize()
	if err != nil {
		return nil, err
	}
	return json.Marshal(certSeal{
		Certificate: norm.Certificate,
		PrivateKey:  norm.PrivateKey,
		Fingerprint: norm.Fingerprint,
		NotBefore:   norm.NotBefore.Format(time.RFC3339Nano),
		NotAfter:    norm.NotAfter.Format(time.RFC3339Nano),
	})
}

// CAConfigFromSealJSON restores CA material from the decrypted blob.
func CAConfigFromSealJSON(raw []byte) (CAConfig, error) {
	var seal certSeal
	if err := json.Unmarshal(raw, &seal); err != nil {
		return CAConfig{}, domain.ErrInvalidSystemSettingsCA
	}
	notBefore, notAfter, err := parseSealValidity(seal.NotBefore, seal.NotAfter, domain.ErrInvalidSystemSettingsCA)
	if err != nil {
		return CAConfig{}, err
	}
	return CAConfig{
		Certificate: seal.Certificate,
		PrivateKey:  seal.PrivateKey,
		Fingerprint: seal.Fingerprint,
		NotBefore:   notBefore,
		NotAfter:    notAfter,
	}.Normalize()
}

// Normalize trims and lowercases server cert fields for storage.
func (c ServerConfig) Normalize() (ServerConfig, error) {
	dns, err := parseRouterAddress(c.DNS)
	if err != nil {
		return ServerConfig{}, domain.ErrInvalidSystemSettingsServer
	}
	out := ServerConfig{
		Certificate: strings.TrimSpace(c.Certificate),
		PrivateKey:  strings.TrimSpace(c.PrivateKey),
		Fingerprint: strings.ToLower(strings.TrimSpace(c.Fingerprint)),
		NotBefore:   c.NotBefore.UTC(),
		NotAfter:    c.NotAfter.UTC(),
		DNS:         dns,
	}
	if err := out.Validate(); err != nil {
		return ServerConfig{}, err
	}
	return out, nil
}

// Validate checks server cert fields.
func (c ServerConfig) Validate() error {
	if c.DNS == "" {
		return domain.ErrInvalidSystemSettingsServer
	}
	return validateCertMaterial(c.Certificate, c.PrivateKey, c.Fingerprint, c.NotBefore, c.NotAfter, domain.ErrInvalidSystemSettingsServer)
}

// SealJSON is the plaintext blob sealed into server_config_enc.
func (c ServerConfig) SealJSON() ([]byte, error) {
	norm, err := c.Normalize()
	if err != nil {
		return nil, err
	}
	return json.Marshal(serverSeal{
		certSeal: certSeal{
			Certificate: norm.Certificate,
			PrivateKey:  norm.PrivateKey,
			Fingerprint: norm.Fingerprint,
			NotBefore:   norm.NotBefore.Format(time.RFC3339Nano),
			NotAfter:    norm.NotAfter.Format(time.RFC3339Nano),
		},
		DNS: norm.DNS,
	})
}

// ServerConfigFromSealJSON restores server cert material from the decrypted blob.
func ServerConfigFromSealJSON(raw []byte) (ServerConfig, error) {
	var seal serverSeal
	if err := json.Unmarshal(raw, &seal); err != nil {
		return ServerConfig{}, domain.ErrInvalidSystemSettingsServer
	}
	notBefore, notAfter, err := parseSealValidity(seal.NotBefore, seal.NotAfter, domain.ErrInvalidSystemSettingsServer)
	if err != nil {
		return ServerConfig{}, err
	}
	return ServerConfig{
		Certificate: seal.Certificate,
		PrivateKey:  seal.PrivateKey,
		Fingerprint: seal.Fingerprint,
		NotBefore:   notBefore,
		NotAfter:    notAfter,
		DNS:         seal.DNS,
	}.Normalize()
}

type certSeal struct {
	Certificate string `json:"certificate"`
	PrivateKey  string `json:"private_key"`
	Fingerprint string `json:"fingerprint"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
}

type serverSeal struct {
	certSeal
	DNS string `json:"dns"`
}

func validateCertMaterial(certificate, privateKey, fingerprint string, notBefore, notAfter time.Time, invalid error) error {
	if certificate == "" || privateKey == "" {
		return invalid
	}
	if utf8.RuneCountInString(certificate) > maxPEMRunes || utf8.RuneCountInString(privateKey) > maxPEMRunes {
		return invalid
	}
	if len(fingerprint) != fingerprintLen {
		return invalid
	}
	if _, err := hex.DecodeString(fingerprint); err != nil {
		return invalid
	}
	if notBefore.IsZero() || notAfter.IsZero() || !notAfter.After(notBefore) {
		return invalid
	}
	return nil
}

func parseSealValidity(notBefore, notAfter string, invalid error) (time.Time, time.Time, error) {
	nb, err := parseSealTime(notBefore)
	if err != nil {
		return time.Time{}, time.Time{}, invalid
	}
	na, err := parseSealTime(notAfter)
	if err != nil {
		return time.Time{}, time.Time{}, invalid
	}
	return nb, na, nil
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

func parseRouterPort(raw string) (string, error) {
	port := strings.TrimSpace(raw)
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return "", domain.ErrInvalidSystemSettingsRouterPort
	}
	return strconv.Itoa(n), nil
}
