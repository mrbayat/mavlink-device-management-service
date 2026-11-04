package systemsettings

import (
	"context"
	"errors"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"

	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	domsystemsettings "mavlink-device-management-service/internal/domain/systemsettings"
)

// SystemSettingsRepository is the PostgreSQL SystemSettingsRepository port.
type SystemSettingsRepository struct {
	pool *pg.Pool
}

// NewSystemSettingsRepository uses the single existing pool.
func NewSystemSettingsRepository(pool *pg.Pool) *SystemSettingsRepository {
	return &SystemSettingsRepository{pool: pool}
}

// Get returns the singleton row or ErrSystemSettingsNotFound.
func (r *SystemSettingsRepository) Get(ctx context.Context) (domsystemsettings.Record, error) {
	got, err := scanSystemSettings(r.pool.QueryRow(ctx, sqlSystemSettingsGet))
	if errors.Is(err, pgx.ErrNoRows) {
		return domsystemsettings.Record{}, domain.ErrSystemSettingsNotFound
	}
	return got, err
}

func scanSystemSettings(row pg.RowScanner) (domsystemsettings.Record, error) {
	var rec domsystemsettings.Record
	if err := row.Scan(
		&rec.CAConfigEnc,
		&rec.ServerConfigEnc,
		&rec.EncKeyID,
		&rec.RouterAddress,
		&rec.RouterPort,
		&rec.CreatedAt,
		&rec.UpdatedAt,
	); err != nil {
		return domsystemsettings.Record{}, err
	}
	rec.CreatedAt = rec.CreatedAt.UTC()
	rec.UpdatedAt = rec.UpdatedAt.UTC()
	return rec, nil
}
