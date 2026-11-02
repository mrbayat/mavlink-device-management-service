package postgres

import (
	"context"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/dmlink"
)

// DMLinkRepository is the PostgreSQL DMLinkRepository port.
type DMLinkRepository struct {
	pool *Pool
}

// NewDMLinkRepository uses the single existing pool.
func NewDMLinkRepository(pool *Pool) *DMLinkRepository {
	return &DMLinkRepository{pool: pool}
}

// Create inserts one DM Link with sealed certificate material.
func (r *DMLinkRepository) Create(ctx context.Context, link dmlink.Link, materialEnc []byte, encKeyID string) error {
	_, err := r.pool.exec(ctx, sqlDMLinkInsert,
		link.ID,
		link.IdentifierID,
		link.DisplayName,
		link.Description,
		string(link.Status),
		materialEnc,
		encKeyID,
		link.Fingerprint,
		link.NotBefore,
		link.NotAfter,
		link.CreatedAt,
		link.UpdatedAt,
		link.DeactivatedAt,
		link.CreatedBy,
		link.UpdatedBy,
		link.DeactivatedBy,
	)
	if isUniqueViolation(err) {
		return domain.ErrDMLinkConflict
	}
	return err
}
