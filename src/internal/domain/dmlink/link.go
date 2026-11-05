package dmlink

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

const (
	// CounterType is the identifier_counters.type for DM Link ids.
	CounterType = "DM_LINK"
	// MinIdentifierID is the first allocated identifier when the counter is empty.
	MinIdentifierID int64 = 1000

	maxDisplayName   = 50
	maxDescription   = 500
	maxClientModeLen = 32
	maxClientDevLen  = 256
	maxBaud          = 4_000_000
	fingerprintLen   = 64
	maxPEMRunes      = 32 << 10
)

// Status is ACTIVE or INACTIVE.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// ListFilter is the repository page and optional search.
type ListFilter struct {
	Status       Status
	DisplayName  string
	IdentifierID int64 // 0 = unset
	Online       *bool // nil = no presence filter
	Limit        int
	Offset       int
}

// ClientLink is the agent-side serial/network link config for a DM Link.
type ClientLink struct {
	Mode   string `json:"mode"`
	Device string `json:"device"`
	Baud   int    `json:"baud"`
}

// Link is one DM Link with sealed client-certificate material at rest.
// Certificate and PrivateKey are held in memory as plaintext; persistence
// stores them sealed in material_enc. enc_key_id stays outside this aggregate.
type Link struct {
	ID            uuid.UUID
	IdentifierID  int64
	DisplayName   string
	Description   string
	ClientLink    ClientLink
	Status        Status
	Certificate   string
	PrivateKey    string
	Fingerprint   string
	NotBefore     time.Time
	NotAfter      time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeactivatedAt *time.Time
	DeletedAt     *time.Time
	CreatedBy     uuid.UUID
	UpdatedBy     uuid.UUID
	DeactivatedBy *uuid.UUID
	DeletedBy     *uuid.UUID
	// Presence is filled by List via LEFT JOIN; nil means treated as offline on the wire.
	Presence *dompresence.EndpointStatus
}

// New builds an active DM Link. identifierID must already be allocated.
// Pass uuid.Nil for id to mint a UUIDv7 (callers that need the CN first pass a pre-minted id).
// clientLink is the create-time default from application config.
func New(
	id uuid.UUID,
	displayName, description string,
	clientLink ClientLink,
	identifierID int64,
	certificate, privateKey, fingerprint string,
	notBefore, notAfter time.Time,
	actor uuid.UUID,
) (Link, error) {
	if err := requireActor(actor); err != nil {
		return Link{}, err
	}
	if identifierID < MinIdentifierID {
		return Link{}, domain.ErrInvalidDMLinkIdentifier
	}
	name, err := parseDisplayName(displayName)
	if err != nil {
		return Link{}, err
	}
	desc, err := parseDescription(description)
	if err != nil {
		return Link{}, err
	}
	clientLink, err = clientLink.Normalize()
	if err != nil {
		return Link{}, err
	}
	cert := strings.TrimSpace(certificate)
	key := strings.TrimSpace(privateKey)
	fp := strings.ToLower(strings.TrimSpace(fingerprint))
	if err := validateMaterial(cert, key, fp, notBefore, notAfter); err != nil {
		return Link{}, err
	}
	if id == uuid.Nil {
		id, err = uuid.NewV7()
		if err != nil {
			return Link{}, err
		}
	}
	now := time.Now().UTC()
	return Link{
		ID:           id,
		IdentifierID: identifierID,
		DisplayName:  name,
		Description:  desc,
		ClientLink:   clientLink,
		Status:       StatusActive,
		Certificate:  cert,
		PrivateKey:   key,
		Fingerprint:  fp,
		NotBefore:    notBefore.UTC(),
		NotAfter:     notAfter.UTC(),
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    actor,
		UpdatedBy:    actor,
	}, nil
}

// Update replaces display_name and description. Status and certificate material are unchanged.
func (l *Link) Update(actor uuid.UUID, displayName, description string) error {
	if err := l.requireMutable(actor); err != nil {
		return err
	}
	name, err := parseDisplayName(displayName)
	if err != nil {
		return err
	}
	desc, err := parseDescription(description)
	if err != nil {
		return err
	}
	l.DisplayName = name
	l.Description = desc
	l.UpdatedBy = actor
	l.UpdatedAt = time.Now().UTC()
	return nil
}

// Deactivate marks an active DM Link inactive.
func (l *Link) Deactivate(actor uuid.UUID) error {
	if err := l.requireMutable(actor); err != nil {
		return err
	}
	if l.Status == StatusInactive {
		return domain.ErrDMLinkAlreadyInactive
	}
	now := time.Now().UTC()
	l.Status = StatusInactive
	l.DeactivatedAt = &now
	l.DeactivatedBy = &actor
	l.UpdatedBy = actor
	l.UpdatedAt = now
	return nil
}

// Activate marks an inactive DM Link active and clears deactivation fields.
func (l *Link) Activate(actor uuid.UUID) error {
	if err := l.requireMutable(actor); err != nil {
		return err
	}
	if l.Status == StatusActive {
		return domain.ErrDMLinkAlreadyActive
	}
	now := time.Now().UTC()
	l.Status = StatusActive
	l.DeactivatedAt = nil
	l.DeactivatedBy = nil
	l.UpdatedBy = actor
	l.UpdatedAt = now
	return nil
}

// Delete soft-deletes the DM Link. Status and sealed material are preserved.
func (l *Link) Delete(actor uuid.UUID) error {
	if err := l.requireMutable(actor); err != nil {
		return err
	}
	now := time.Now().UTC()
	l.DeletedAt = &now
	l.DeletedBy = &actor
	l.UpdatedBy = actor
	l.UpdatedAt = now
	return nil
}

// MaterialSealJSON is the plaintext blob sealed into material_enc.
// Only certificate and private_key are sealed; fingerprint and validity stay plaintext columns.
func (l Link) MaterialSealJSON() ([]byte, error) {
	if err := validateMaterial(l.Certificate, l.PrivateKey, l.Fingerprint, l.NotBefore, l.NotAfter); err != nil {
		return nil, err
	}
	return json.Marshal(materialSeal{
		Certificate: l.Certificate,
		PrivateKey:  l.PrivateKey,
	})
}

// MaterialFromSealJSON restores certificate and private key from the decrypted blob.
func MaterialFromSealJSON(raw []byte) (certificate, privateKey string, err error) {
	var seal materialSeal
	if err := json.Unmarshal(raw, &seal); err != nil {
		return "", "", domain.ErrInvalidDMLink
	}
	cert := strings.TrimSpace(seal.Certificate)
	key := strings.TrimSpace(seal.PrivateKey)
	if cert == "" || key == "" {
		return "", "", domain.ErrInvalidDMLink
	}
	if utf8.RuneCountInString(cert) > maxPEMRunes || utf8.RuneCountInString(key) > maxPEMRunes {
		return "", "", domain.ErrInvalidDMLink
	}
	return cert, key, nil
}

type materialSeal struct {
	Certificate string `json:"certificate"`
	PrivateKey  string `json:"private_key"`
}

func requireActor(actor uuid.UUID) error {
	if actor == uuid.Nil {
		return domain.ErrInvalidCreatedBy
	}
	return nil
}

// requireMutable rejects nil actors and soft-deleted links (treated as not found).
func (l *Link) requireMutable(actor uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if l.DeletedAt != nil {
		return domain.ErrDMLinkNotFound
	}
	return nil
}

func parseDisplayName(s string) (string, error) {
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	if n < 1 || n > maxDisplayName || hasControl(s) {
		return "", domain.ErrInvalidDisplayName
	}
	return s, nil
}

func parseDescription(s string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxDescription || hasControl(s) {
		return "", domain.ErrInvalidDescription
	}
	return s, nil
}

// Normalize trims and validates client link fields.
func (c ClientLink) Normalize() (ClientLink, error) {
	out := ClientLink{
		Mode:   strings.TrimSpace(c.Mode),
		Device: strings.TrimSpace(c.Device),
		Baud:   c.Baud,
	}
	if err := out.Validate(); err != nil {
		return ClientLink{}, err
	}
	return out, nil
}

// Validate checks client link fields.
func (c ClientLink) Validate() error {
	modeLen := utf8.RuneCountInString(c.Mode)
	if modeLen < 1 || modeLen > maxClientModeLen || hasControl(c.Mode) {
		return domain.ErrInvalidDMLinkClientLink
	}
	devLen := utf8.RuneCountInString(c.Device)
	if devLen < 1 || devLen > maxClientDevLen || hasControl(c.Device) {
		return domain.ErrInvalidDMLinkClientLink
	}
	if c.Baud < 1 || c.Baud > maxBaud {
		return domain.ErrInvalidDMLinkClientLink
	}
	return nil
}

func validateMaterial(cert, key, fingerprint string, notBefore, notAfter time.Time) error {
	if cert == "" || key == "" {
		return domain.ErrInvalidDMLink
	}
	if utf8.RuneCountInString(cert) > maxPEMRunes || utf8.RuneCountInString(key) > maxPEMRunes {
		return domain.ErrInvalidDMLink
	}
	if len(fingerprint) != fingerprintLen {
		return domain.ErrInvalidDMLink
	}
	if _, err := hex.DecodeString(fingerprint); err != nil {
		return domain.ErrInvalidDMLink
	}
	if notBefore.IsZero() || notAfter.IsZero() || !notAfter.After(notBefore) {
		return domain.ErrInvalidDMLink
	}
	return nil
}

func hasControl(s string) bool {
	return strings.ContainsFunc(s, unicode.IsControl)
}
