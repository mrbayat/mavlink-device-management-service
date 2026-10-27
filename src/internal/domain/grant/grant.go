package grant

import (
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/identity"
)

// ModeFullDuplex is the only grant mode in this phase.
const ModeFullDuplex = "full-duplex"

// Status is ACTIVE or INACTIVE.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// ListFilter is the repository page and optional search.
type ListFilter struct {
	DeviceID uuid.UUID
	GCSID    uuid.UUID
	Status   Status
	Limit    int
	Offset   int
}

// Grant is one DEVICE–GCS pair.
type Grant struct {
	ID            uuid.UUID
	DeviceID      uuid.UUID
	DeviceName    string
	GCSID         uuid.UUID
	GCSName       string
	Mode          string
	Status        Status
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeactivatedAt *time.Time
	CreatedBy     uuid.UUID
	UpdatedBy     uuid.UUID
	DeactivatedBy *uuid.UUID
}

// New builds an active full-duplex grant. It does not look up identities.
func New(deviceID, gcsID uuid.UUID) (Grant, error) {
	if deviceID == uuid.Nil || gcsID == uuid.Nil || deviceID == gcsID {
		return Grant{}, domain.ErrInvalidGrantEndpoints
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Grant{}, err
	}
	now := time.Now().UTC()
	return Grant{
		ID:        id,
		DeviceID:  deviceID,
		GCSID:     gcsID,
		Mode:      ModeFullDuplex,
		Status:    StatusActive,
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: identity.SystemActorID,
		UpdatedBy: identity.SystemActorID,
	}, nil
}

// Deactivate marks an active grant inactive.
func (g *Grant) Deactivate() error {
	if g.Status == StatusInactive {
		return domain.ErrAlreadyInactive
	}
	now := time.Now().UTC()
	actor := identity.SystemActorID
	g.Status = StatusInactive
	g.DeactivatedAt = &now
	g.DeactivatedBy = &actor
	g.UpdatedBy = actor
	g.UpdatedAt = now
	return nil
}

// Activate marks an inactive grant active and clears deactivation fields.
func (g *Grant) Activate() error {
	if g.Status == StatusActive {
		return domain.ErrAlreadyActive
	}
	now := time.Now().UTC()
	g.Status = StatusActive
	g.DeactivatedAt = nil
	g.DeactivatedBy = nil
	g.UpdatedBy = identity.SystemActorID
	g.UpdatedAt = now
	return nil
}
