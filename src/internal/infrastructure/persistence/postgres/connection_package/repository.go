package connectionpackage

import (
	"context"
	"errors"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/connection"
)

// ConnectionPackageRepository is the PostgreSQL ConnectionPackageRepository port.
type ConnectionPackageRepository struct {
	pool *pg.Pool
}

// NewConnectionPackageRepository uses the single existing pool.
func NewConnectionPackageRepository(pool *pg.Pool) *ConnectionPackageRepository {
	return &ConnectionPackageRepository{pool: pool}
}

// Create inserts one connection package zip.
func (r *ConnectionPackageRepository) Create(ctx context.Context, pkg connection.Package) error {
	_, err := r.pool.Exec(ctx, sqlConnectionPackageInsert,
		pkg.ID,
		pkg.ConnectionID,
		pkg.Name,
		pkg.BinaryData,
		pkg.CreatedAt,
		pkg.CreatedBy,
		pkg.ExpiresAt,
		pkg.Used,
		pkg.UsedAt,
	)
	return err
}

// GetWithBinary returns one package including binary_data, or ErrConnectionPackageNotFound.
func (r *ConnectionPackageRepository) GetWithBinary(ctx context.Context, id uuid.UUID) (connection.Package, error) {
	got, err := scanConnectionPackage(r.pool.QueryRow(ctx, sqlConnectionPackageGetWithBinary, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return connection.Package{}, domain.ErrConnectionPackageNotFound
	}
	return got, err
}

// MarkUsed flips used only when the row is still unused, or ErrConnectionPackageNotFound.
func (r *ConnectionPackageRepository) MarkUsed(ctx context.Context, pkg connection.Package) error {
	tag, err := r.pool.Exec(ctx, sqlConnectionPackageMarkUsed, pkg.ID, pkg.UsedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrConnectionPackageNotFound
	}
	return nil
}

func scanConnectionPackage(row pg.RowScanner) (connection.Package, error) {
	var got connection.Package
	err := row.Scan(
		&got.ID,
		&got.ConnectionID,
		&got.Name,
		&got.BinaryData,
		&got.CreatedAt,
		&got.CreatedBy,
		&got.ExpiresAt,
		&got.Used,
		&got.UsedAt,
	)
	return got, err
}
