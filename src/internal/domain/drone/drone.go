package drone

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

const (
	maxDisplayName = 50
	maxDescription = 500
	maxTypeName    = 128
)

// Status is ACTIVE or INACTIVE.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// ListFilter is the repository page and optional search.
type ListFilter struct {
	Type        string
	Status      Status
	DisplayName string
	Limit       int
	Offset      int
}

// Drone is one registered airframe.
type Drone struct {
	ID            uuid.UUID
	DisplayName   string
	Type          string
	Description   string
	Status        Status
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeactivatedAt *time.Time
	DeletedAt     *time.Time
	CreatedBy     uuid.UUID
	UpdatedBy     uuid.UUID
	DeactivatedBy *uuid.UUID
	DeletedBy     *uuid.UUID
}

// New builds an active drone with a UUIDv7 id. typeName must be a drone_types.name.
func New(displayName, typeName, description string, actor uuid.UUID) (Drone, error) {
	if err := requireActor(actor); err != nil {
		return Drone{}, err
	}
	name, typ, desc, err := parseFields(displayName, typeName, description)
	if err != nil {
		return Drone{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Drone{}, err
	}
	now := time.Now().UTC()
	return Drone{
		ID:          id,
		DisplayName: name,
		Type:        typ,
		Description: desc,
		Status:      StatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   actor,
		UpdatedBy:   actor,
	}, nil
}

// Update replaces display_name, type, and description. Status is unchanged.
func (d *Drone) Update(actor uuid.UUID, displayName, typeName, description string) error {
	if err := d.requireMutable(actor); err != nil {
		return err
	}
	name, typ, desc, err := parseFields(displayName, typeName, description)
	if err != nil {
		return err
	}
	d.DisplayName = name
	d.Type = typ
	d.Description = desc
	d.UpdatedBy = actor
	d.UpdatedAt = time.Now().UTC()
	return nil
}

// Deactivate marks an active drone inactive.
func (d *Drone) Deactivate(actor uuid.UUID) error {
	if err := d.requireMutable(actor); err != nil {
		return err
	}
	if d.Status == StatusInactive {
		return domain.ErrDroneAlreadyInactive
	}
	now := time.Now().UTC()
	d.Status = StatusInactive
	d.DeactivatedAt = &now
	d.DeactivatedBy = &actor
	d.UpdatedBy = actor
	d.UpdatedAt = now
	return nil
}

// Activate marks an inactive drone active and clears deactivation fields.
func (d *Drone) Activate(actor uuid.UUID) error {
	if err := d.requireMutable(actor); err != nil {
		return err
	}
	if d.Status == StatusActive {
		return domain.ErrDroneAlreadyActive
	}
	now := time.Now().UTC()
	d.Status = StatusActive
	d.DeactivatedAt = nil
	d.DeactivatedBy = nil
	d.UpdatedBy = actor
	d.UpdatedAt = now
	return nil
}

// Delete soft-deletes the drone. Status is preserved.
func (d *Drone) Delete(actor uuid.UUID) error {
	if err := d.requireMutable(actor); err != nil {
		return err
	}
	now := time.Now().UTC()
	d.DeletedAt = &now
	d.DeletedBy = &actor
	d.UpdatedBy = actor
	d.UpdatedAt = now
	return nil
}

func requireActor(actor uuid.UUID) error {
	if actor == uuid.Nil {
		return domain.ErrInvalidCreatedBy
	}
	return nil
}

// requireMutable rejects nil actors and soft-deleted drones (treated as not found).
func (d *Drone) requireMutable(actor uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if d.DeletedAt != nil {
		return domain.ErrDroneNotFound
	}
	return nil
}

func parseFields(displayName, typeName, description string) (string, string, string, error) {
	name, err := parseDisplayName(displayName)
	if err != nil {
		return "", "", "", err
	}
	typ, err := parseType(typeName)
	if err != nil {
		return "", "", "", err
	}
	desc, err := parseDescription(description)
	if err != nil {
		return "", "", "", err
	}
	return name, typ, desc, nil
}

func parseType(s string) (string, error) {
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	if n < 1 || n > maxTypeName || hasControl(s) {
		return "", domain.ErrInvalidDroneType
	}
	return s, nil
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
