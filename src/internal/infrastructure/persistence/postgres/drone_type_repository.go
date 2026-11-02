package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain/dronetype"
)

// DroneTypeRepository is the PostgreSQL DroneTypeRepository port.
type DroneTypeRepository struct {
	pool *Pool
}

// NewDroneTypeRepository uses the single existing pool.
func NewDroneTypeRepository(pool *Pool) *DroneTypeRepository {
	return &DroneTypeRepository{pool: pool}
}

// List returns all rows ordered by name.
func (r *DroneTypeRepository) List(ctx context.Context) ([]dronetype.DroneType, error) {
	rows, err := r.pool.query(ctx, sqlDroneTypeList)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dronetype.DroneType, error) {
		return scanDroneType(row)
	})
}

func scanDroneType(row rowScanner) (dronetype.DroneType, error) {
	var got dronetype.DroneType
	if err := row.Scan(&got.Name, &got.CreatedAt, &got.UpdatedAt); err != nil {
		return dronetype.DroneType{}, err
	}
	got.CreatedAt = got.CreatedAt.UTC()
	got.UpdatedAt = got.UpdatedAt.UTC()
	return got, nil
}
