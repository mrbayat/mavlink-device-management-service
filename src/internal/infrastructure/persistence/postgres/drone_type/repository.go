package dronetype

import (
	"context"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"

	"github.com/jackc/pgx/v5"

	domdronetype "mavlink-device-management-service/internal/domain/dronetype"
)

// DroneTypeRepository is the PostgreSQL DroneTypeRepository port.
type DroneTypeRepository struct {
	pool *pg.Pool
}

// NewDroneTypeRepository uses the single existing pool.
func NewDroneTypeRepository(pool *pg.Pool) *DroneTypeRepository {
	return &DroneTypeRepository{pool: pool}
}

// List returns all rows ordered by name.
func (r *DroneTypeRepository) List(ctx context.Context) ([]domdronetype.DroneType, error) {
	rows, err := r.pool.Query(ctx, sqlDroneTypeList)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domdronetype.DroneType, error) {
		return scanDroneType(row)
	})
}

// Exists reports whether a drone type name is present.
func (r *DroneTypeRepository) Exists(ctx context.Context, name string) (bool, error) {
	var ok bool
	if err := r.pool.QueryRow(ctx, sqlDroneTypeExists, name).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

func scanDroneType(row pg.RowScanner) (domdronetype.DroneType, error) {
	var got domdronetype.DroneType
	if err := row.Scan(&got.Name, &got.CreatedAt, &got.UpdatedAt); err != nil {
		return domdronetype.DroneType{}, err
	}
	got.CreatedAt = got.CreatedAt.UTC()
	got.UpdatedAt = got.UpdatedAt.UTC()
	return got, nil
}
