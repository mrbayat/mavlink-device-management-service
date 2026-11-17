package connection

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

const maxDescription = 200

// Status is ACTIVE or INACTIVE.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// ListFilter is the repository page plus optional endpoint and presence filters.
type ListFilter struct {
	DMLinkID         uuid.UUID      // uuid.Nil = no filter
	GCSControllerID  uuid.UUID      // uuid.Nil = no filter
	PresenceStatus   PresenceStatus // empty = no presence filter
	Limit            int
	Offset           int
}

// ListItem is one connection row enriched with endpoint display fields.
// Soft-deleted endpoints keep their ids but leave display fields empty.
type ListItem struct {
	ID                        uuid.UUID
	DroneID                   uuid.UUID
	DMLinkID                  uuid.UUID
	GCSControllerID           uuid.UUID
	Status                    Status
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
	DroneDisplayName          string
	DroneType                 string
	DMLinkDisplayName         string
	DMLinkIdentifierID        int64
	GCSControllerDisplayName  string
	GCSControllerIdentifierID int64
	PresenceStatus            PresenceStatus
	DMLinkPresence            *dompresence.EndpointStatus
	GCSControllerPresence     *dompresence.EndpointStatus
}

// Connection links one drone, DM Link, and GCS Controller.
type Connection struct {
	ID              uuid.UUID
	Description     string
	DroneID         uuid.UUID
	DMLinkID        uuid.UUID
	GCSControllerID uuid.UUID
	Status          Status
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeactivatedAt   *time.Time
	CreatedBy       uuid.UUID
	UpdatedBy       uuid.UUID
	DeactivatedBy   *uuid.UUID
}

// New builds an active connection. Pass uuid.Nil for id to mint a UUIDv7.
func New(
	id uuid.UUID,
	description string,
	droneID, dmLinkID, gcsControllerID, actor uuid.UUID,
) (Connection, error) {
	if err := requireActor(actor); err != nil {
		return Connection{}, err
	}
	desc, err := parseDescription(description)
	if err != nil {
		return Connection{}, err
	}
	if err := requireRefs(droneID, dmLinkID, gcsControllerID); err != nil {
		return Connection{}, err
	}
	if id == uuid.Nil {
		id, err = uuid.NewV7()
		if err != nil {
			return Connection{}, err
		}
	}
	now := time.Now().UTC()
	return Connection{
		ID:              id,
		Description:     desc,
		DroneID:         droneID,
		DMLinkID:        dmLinkID,
		GCSControllerID: gcsControllerID,
		Status:          StatusActive,
		CreatedAt:       now,
		UpdatedAt:       now,
		CreatedBy:       actor,
		UpdatedBy:       actor,
	}, nil
}

// Update replaces description and endpoint ids. Status is unchanged.
func (c *Connection) Update(
	actor uuid.UUID,
	description string,
	droneID, dmLinkID, gcsControllerID uuid.UUID,
) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	desc, err := parseDescription(description)
	if err != nil {
		return err
	}
	if err := requireRefs(droneID, dmLinkID, gcsControllerID); err != nil {
		return err
	}
	c.Description = desc
	c.DroneID = droneID
	c.DMLinkID = dmLinkID
	c.GCSControllerID = gcsControllerID
	c.UpdatedBy = actor
	c.UpdatedAt = time.Now().UTC()
	return nil
}

// Deactivate marks an active connection inactive.
func (c *Connection) Deactivate(actor uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if c.Status == StatusInactive {
		return domain.ErrConnectionAlreadyInactive
	}
	now := time.Now().UTC()
	c.Status = StatusInactive
	c.DeactivatedAt = &now
	c.DeactivatedBy = &actor
	c.UpdatedBy = actor
	c.UpdatedAt = now
	return nil
}

// Activate marks an inactive connection active and clears deactivation fields.
func (c *Connection) Activate(actor uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if c.Status == StatusActive {
		return domain.ErrConnectionAlreadyActive
	}
	now := time.Now().UTC()
	c.Status = StatusActive
	c.DeactivatedAt = nil
	c.DeactivatedBy = nil
	c.UpdatedBy = actor
	c.UpdatedAt = now
	return nil
}

func requireActor(actor uuid.UUID) error {
	if actor == uuid.Nil {
		return domain.ErrInvalidCreatedBy
	}
	return nil
}

func requireRefs(droneID, dmLinkID, gcsControllerID uuid.UUID) error {
	if droneID == uuid.Nil || dmLinkID == uuid.Nil || gcsControllerID == uuid.Nil {
		return domain.ErrInvalidConnection
	}
	return nil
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
