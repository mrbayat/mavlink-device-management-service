package gcscontroller

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

const (
	// CounterType is the identifier_counters.type for GCS Controller ids.
	CounterType = "GCS_CONTROLLER"
	// MinIdentifierID is the first allocated identifier when the counter is empty.
	MinIdentifierID int64 = 1000

	maxDisplayName = 50
	maxDescription = 500
	fingerprintLen = 64
	maxPEMRunes    = 32 << 10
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
	Limit        int
	Offset       int
}

// Controller is one GCS Controller with sealed client-certificate material at rest.
// Certificate and PrivateKey are held in memory as plaintext; persistence
// stores them sealed in material_enc. enc_key_id stays outside this aggregate.
type Controller struct {
	ID            uuid.UUID
	IdentifierID  int64
	DisplayName   string
	Description   string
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
}

// New builds an active GCS Controller. identifierID must already be allocated.
// Pass uuid.Nil for id to mint a UUIDv7 (callers that need the CN first pass a pre-minted id).
func New(
	id uuid.UUID,
	displayName, description string,
	identifierID int64,
	certificate, privateKey, fingerprint string,
	notBefore, notAfter time.Time,
	actor uuid.UUID,
) (Controller, error) {
	if err := requireActor(actor); err != nil {
		return Controller{}, err
	}
	if identifierID < MinIdentifierID {
		return Controller{}, domain.ErrInvalidGCSControllerIdentifier
	}
	name, err := parseDisplayName(displayName)
	if err != nil {
		return Controller{}, err
	}
	desc, err := parseDescription(description)
	if err != nil {
		return Controller{}, err
	}
	cert := strings.TrimSpace(certificate)
	key := strings.TrimSpace(privateKey)
	fp := strings.ToLower(strings.TrimSpace(fingerprint))
	if err := validateMaterial(cert, key, fp, notBefore, notAfter); err != nil {
		return Controller{}, err
	}
	if id == uuid.Nil {
		id, err = uuid.NewV7()
		if err != nil {
			return Controller{}, err
		}
	}
	now := time.Now().UTC()
	return Controller{
		ID:           id,
		IdentifierID: identifierID,
		DisplayName:  name,
		Description:  desc,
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
func (c *Controller) Update(actor uuid.UUID, displayName, description string) error {
	if err := c.requireMutable(actor); err != nil {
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
	c.DisplayName = name
	c.Description = desc
	c.UpdatedBy = actor
	c.UpdatedAt = time.Now().UTC()
	return nil
}

// Deactivate marks an active GCS Controller inactive.
func (c *Controller) Deactivate(actor uuid.UUID) error {
	if err := c.requireMutable(actor); err != nil {
		return err
	}
	if c.Status == StatusInactive {
		return domain.ErrGCSControllerAlreadyInactive
	}
	now := time.Now().UTC()
	c.Status = StatusInactive
	c.DeactivatedAt = &now
	c.DeactivatedBy = &actor
	c.UpdatedBy = actor
	c.UpdatedAt = now
	return nil
}

// Activate marks an inactive GCS Controller active and clears deactivation fields.
func (c *Controller) Activate(actor uuid.UUID) error {
	if err := c.requireMutable(actor); err != nil {
		return err
	}
	if c.Status == StatusActive {
		return domain.ErrGCSControllerAlreadyActive
	}
	now := time.Now().UTC()
	c.Status = StatusActive
	c.DeactivatedAt = nil
	c.DeactivatedBy = nil
	c.UpdatedBy = actor
	c.UpdatedAt = now
	return nil
}

// Delete soft-deletes the GCS Controller. Status and sealed material are preserved.
func (c *Controller) Delete(actor uuid.UUID) error {
	if err := c.requireMutable(actor); err != nil {
		return err
	}
	now := time.Now().UTC()
	c.DeletedAt = &now
	c.DeletedBy = &actor
	c.UpdatedBy = actor
	c.UpdatedAt = now
	return nil
}

// MaterialSealJSON is the plaintext blob sealed into material_enc.
// Only certificate and private_key are sealed; fingerprint and validity stay plaintext columns.
func (c Controller) MaterialSealJSON() ([]byte, error) {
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
		return "", "", domain.ErrInvalidGCSController
	}
	cert := strings.TrimSpace(seal.Certificate)
	key := strings.TrimSpace(seal.PrivateKey)
	if cert == "" || key == "" {
		return "", "", domain.ErrInvalidGCSController
	}
	if utf8.RuneCountInString(cert) > maxPEMRunes || utf8.RuneCountInString(key) > maxPEMRunes {
		return "", "", domain.ErrInvalidGCSController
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

// requireMutable rejects nil actors and soft-deleted controllers (treated as not found).
func (c *Controller) requireMutable(actor uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if c.DeletedAt != nil {
		return domain.ErrGCSControllerNotFound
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

func validateMaterial(cert, key, fingerprint string, notBefore, notAfter time.Time) error {
	if cert == "" || key == "" {
		return domain.ErrInvalidGCSController
	}
	if utf8.RuneCountInString(cert) > maxPEMRunes || utf8.RuneCountInString(key) > maxPEMRunes {
		return domain.ErrInvalidGCSController
	}
	if len(fingerprint) != fingerprintLen {
		return domain.ErrInvalidGCSController
	}
	if _, err := hex.DecodeString(fingerprint); err != nil {
		return domain.ErrInvalidGCSController
	}
	if notBefore.IsZero() || notAfter.IsZero() || !notAfter.After(notBefore) {
		return domain.ErrInvalidGCSController
	}
	return nil
}

func hasControl(s string) bool {
	return strings.ContainsFunc(s, unicode.IsControl)
}
