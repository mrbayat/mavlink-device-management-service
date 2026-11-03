package connection

import (
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

// Package is one generated zip bundle for a connection.
type Package struct {
	ID           uuid.UUID
	ConnectionID uuid.UUID
	BinaryData   []byte
	CreatedAt    time.Time
	CreatedBy    uuid.UUID
	ExpiresAt    time.Time
	Used         bool
	UsedAt       *time.Time
}

// NewPackage builds an unused package with a UUIDv7 id and download expiry.
func NewPackage(connectionID uuid.UUID, binary []byte, actor uuid.UUID, ttl time.Duration) (Package, error) {
	if actor == uuid.Nil {
		return Package{}, domain.ErrInvalidCreatedBy
	}
	if connectionID == uuid.Nil {
		return Package{}, domain.ErrInvalidConnection
	}
	if len(binary) == 0 {
		return Package{}, domain.ErrInvalidConnectionPackage
	}
	if ttl <= 0 {
		return Package{}, domain.ErrInvalidConnectionPackage
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Package{}, err
	}
	now := time.Now().UTC()
	return Package{
		ID:           id,
		ConnectionID: connectionID,
		BinaryData:   append([]byte(nil), binary...),
		CreatedAt:    now,
		CreatedBy:    actor,
		ExpiresAt:    now.Add(ttl),
		Used:         false,
	}, nil
}
