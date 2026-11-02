package postgres

import (
	"context"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/drone"
)

// DroneRepository is the PostgreSQL DroneRepository port.
type DroneRepository struct {
	pool *Pool
}

// NewDroneRepository uses the single existing pool.
func NewDroneRepository(pool *Pool) *DroneRepository {
	return &DroneRepository{pool: pool}
}

// Create inserts one active drone.
func (r *DroneRepository) Create(ctx context.Context, d drone.Drone) error {
	_, err := r.pool.exec(ctx, sqlDroneInsert,
		d.ID,
		d.DisplayName,
		d.Type,
		d.Description,
		string(d.Status),
		d.CreatedAt,
		d.UpdatedAt,
		d.DeactivatedAt,
		d.CreatedBy,
		d.UpdatedBy,
		d.DeactivatedBy,
	)
	if isForeignKeyViolation(err) {
		return domain.ErrInvalidDroneType
	}
	return err
}
