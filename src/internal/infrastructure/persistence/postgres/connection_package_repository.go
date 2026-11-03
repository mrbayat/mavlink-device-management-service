package postgres

import (
	"context"

	"mavlink-device-management-service/internal/domain/connection"
)

// ConnectionPackageRepository is the PostgreSQL ConnectionPackageRepository port.
type ConnectionPackageRepository struct {
	pool *Pool
}

// NewConnectionPackageRepository uses the single existing pool.
func NewConnectionPackageRepository(pool *Pool) *ConnectionPackageRepository {
	return &ConnectionPackageRepository{pool: pool}
}

// Create inserts one connection package zip.
func (r *ConnectionPackageRepository) Create(ctx context.Context, pkg connection.Package) error {
	_, err := r.pool.exec(ctx, sqlConnectionPackageInsert,
		pkg.ID,
		pkg.ConnectionID,
		pkg.BinaryData,
		pkg.CreatedAt,
		pkg.CreatedBy,
		pkg.ExpiresAt,
		pkg.Used,
		pkg.UsedAt,
	)
	return err
}
