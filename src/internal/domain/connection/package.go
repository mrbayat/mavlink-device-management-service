package connection

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

// Package is one generated zip bundle for a connection.
type Package struct {
	ID           uuid.UUID
	ConnectionID uuid.UUID
	Name         string
	BinaryData   []byte
	CreatedAt    time.Time
	CreatedBy    uuid.UUID
	ExpiresAt    time.Time
	Used         bool
	UsedAt       *time.Time
}

// BuildPackageName builds the download filename from endpoint display fields.
// Format: "{drone} {dmLink}({id}) {gcs}({id}).zip"
func BuildPackageName(droneName, dmLinkName string, dmLinkID int64, gcsName string, gcsID int64) (string, error) {
	droneName = strings.TrimSpace(droneName)
	dmLinkName = strings.TrimSpace(dmLinkName)
	gcsName = strings.TrimSpace(gcsName)
	if droneName == "" || dmLinkName == "" || gcsName == "" || dmLinkID <= 0 || gcsID <= 0 {
		return "", domain.ErrInvalidConnectionPackage
	}
	return fmt.Sprintf("%s %s(%d) %s(%d).zip", droneName, dmLinkName, dmLinkID, gcsName, gcsID), nil
}

// NewPackage builds an unused package with a UUIDv7 id and download expiry.
func NewPackage(connectionID uuid.UUID, name string, binary []byte, actor uuid.UUID, ttl time.Duration) (Package, error) {
	if actor == uuid.Nil {
		return Package{}, domain.ErrInvalidCreatedBy
	}
	if connectionID == uuid.Nil {
		return Package{}, domain.ErrInvalidConnection
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return Package{}, domain.ErrInvalidConnectionPackage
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
		Name:         name,
		BinaryData:   append([]byte(nil), binary...),
		CreatedAt:    now,
		CreatedBy:    actor,
		ExpiresAt:    now.Add(ttl),
		Used:         false,
	}, nil
}

// MarkUsed flips the one-time download flag, or ErrConnectionPackageNotFound if already used.
func (p *Package) MarkUsed() error {
	if p.Used {
		return domain.ErrConnectionPackageNotFound
	}
	now := time.Now().UTC()
	p.Used = true
	p.UsedAt = &now
	return nil
}
