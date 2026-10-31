package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/systemsettings"
)

// SystemSettingsRepository is the PostgreSQL SystemSettingsRepository port.
type SystemSettingsRepository struct {
	pool *Pool
}

// NewSystemSettingsRepository uses the single existing pool.
func NewSystemSettingsRepository(pool *Pool) *SystemSettingsRepository {
	return &SystemSettingsRepository{pool: pool}
}

// Get returns the singleton row or ErrSystemSettingsNotFound.
func (r *SystemSettingsRepository) Get(ctx context.Context) (systemsettings.Record, error) {
	got, err := scanSystemSettings(r.pool.queryRow(ctx, sqlSystemSettingsGet))
	if errors.Is(err, pgx.ErrNoRows) {
		return systemsettings.Record{}, domain.ErrSystemSettingsNotFound
	}
	return got, err
}

func scanSystemSettings(row rowScanner) (systemsettings.Record, error) {
	var rec systemsettings.Record
	if err := row.Scan(
		&rec.CAConfigEnc,
		&rec.ServerConfigEnc,
		&rec.EncKeyID,
		&rec.RouterAddress,
		&rec.CreatedAt,
		&rec.UpdatedAt,
	); err != nil {
		return systemsettings.Record{}, err
	}
	rec.CreatedAt = rec.CreatedAt.UTC()
	rec.UpdatedAt = rec.UpdatedAt.UTC()
	return rec, nil
}
