package postgres

import (
	"context"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/connection"
)

// ConnectionRepository is the PostgreSQL ConnectionRepository port.
type ConnectionRepository struct {
	pool *Pool
}

// NewConnectionRepository uses the single existing pool.
func NewConnectionRepository(pool *Pool) *ConnectionRepository {
	return &ConnectionRepository{pool: pool}
}

// Create inserts one active connection.
func (r *ConnectionRepository) Create(ctx context.Context, c connection.Connection) error {
	_, err := r.pool.exec(ctx, sqlConnectionInsert,
		c.ID,
		c.Description,
		c.DroneID,
		c.DMLinkID,
		c.GCSControllerID,
		string(c.Status),
		c.CreatedAt,
		c.UpdatedAt,
		c.DeactivatedAt,
		c.CreatedBy,
		c.UpdatedBy,
		c.DeactivatedBy,
	)
	if isUniqueViolation(err) {
		return domain.ErrConnectionConflict
	}
	return err
}
