package identity

import (
	"encoding/hex"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

const (
	maxDisplayName = 128
	maxDescription = 512
	fingerprintLen = 64
)

// SystemActorID is kept for historical rows and mental migration. New operator
// writes use the authenticated user, not this constant.
var SystemActorID = uuid.MustParse("01900000-0000-7000-8000-000000000001")

// Role is DEVICE or GCS.
type Role string

const (
	RoleDevice Role = "DEVICE"
	RoleGCS    Role = "GCS"
)

// Status is ACTIVE or INACTIVE.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// ListFilter is the repository page and optional search.
type ListFilter struct {
	Role        Role
	Status      Status
	DisplayName string
	Limit       int
	Offset      int
}

// Identity is one device or GCS record.
type Identity struct {
	ID            uuid.UUID
	Role          Role
	Fingerprint   string
	Status        Status
	DisplayName   string
	Description   string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeactivatedAt *time.Time
	CreatedBy     uuid.UUID
	UpdatedBy     uuid.UUID
	DeactivatedBy *uuid.UUID
}

// New builds an active identity with a UUIDv7 id and no fingerprint.
func New(role Role, displayName, description string, actor uuid.UUID) (Identity, error) {
	if err := requireActor(actor); err != nil {
		return Identity{}, err
	}
	role, err := parseRole(role)
	if err != nil {
		return Identity{}, err
	}
	name, err := parseDisplayName(displayName)
	if err != nil {
		return Identity{}, err
	}
	desc, err := parseDescription(description)
	if err != nil {
		return Identity{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Identity{}, err
	}
	now := time.Now().UTC()
	return Identity{
		ID:          id,
		Role:        role,
		Status:      StatusActive,
		DisplayName: name,
		Description: desc,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   actor,
		UpdatedBy:   actor,
	}, nil
}

// SetFingerprint stores a normalized fingerprint. A later call replaces it.
func (i *Identity) SetFingerprint(actor uuid.UUID, fingerprint string) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	fp, err := normalizeFingerprint(fingerprint)
	if err != nil {
		return err
	}
	i.Fingerprint = fp
	i.UpdatedBy = actor
	i.UpdatedAt = time.Now().UTC()
	return nil
}

// Deactivate marks an active identity inactive.
func (i *Identity) Deactivate(actor uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if i.Status == StatusInactive {
		return domain.ErrAlreadyInactive
	}
	now := time.Now().UTC()
	i.Status = StatusInactive
	i.DeactivatedAt = &now
	i.DeactivatedBy = &actor
	i.UpdatedBy = actor
	i.UpdatedAt = now
	return nil
}

// Activate marks an inactive identity active and clears deactivation fields.
func (i *Identity) Activate(actor uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if i.Status == StatusActive {
		return domain.ErrAlreadyActive
	}
	now := time.Now().UTC()
	i.Status = StatusActive
	i.DeactivatedAt = nil
	i.DeactivatedBy = nil
	i.UpdatedBy = actor
	i.UpdatedAt = now
	return nil
}

func requireActor(actor uuid.UUID) error {
	if actor == uuid.Nil {
		return domain.ErrInvalidCreatedBy
	}
	return nil
}

func parseRole(role Role) (Role, error) {
	switch role {
	case RoleDevice, RoleGCS:
		return role, nil
	default:
		return "", domain.ErrInvalidRole
	}
}

func normalizeFingerprint(s string) (string, error) {
	if len(s) != fingerprintLen {
		return "", domain.ErrInvalidFingerprint
	}
	if _, err := hex.DecodeString(s); err != nil {
		return "", domain.ErrInvalidFingerprint
	}
	return strings.ToLower(s), nil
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

func hasControl(s string) bool {
	return strings.ContainsFunc(s, unicode.IsControl)
}
