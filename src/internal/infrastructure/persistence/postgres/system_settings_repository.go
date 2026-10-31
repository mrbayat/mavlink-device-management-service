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

// Get returns the non-secret singleton fields or ErrSystemSettingsNotFound.
func (r *SystemSettingsRepository) Get(ctx context.Context) (systemsettings.PublicView, error) {
	got, err := scanSystemSettings(r.pool.queryRow(ctx, sqlSystemSettingsGet))
	if errors.Is(err, pgx.ErrNoRows) {
		return systemsettings.PublicView{}, domain.ErrSystemSettingsNotFound
	}
	return got, err
}

func scanSystemSettings(row rowScanner) (systemsettings.PublicView, error) {
	var view systemsettings.PublicView
	if err := row.Scan(&view.RouterAddress, &view.CreatedAt, &view.UpdatedAt); err != nil {
		return systemsettings.PublicView{}, err
	}
	view.CreatedAt = view.CreatedAt.UTC()
	view.UpdatedAt = view.UpdatedAt.UTC()
	return view, nil
}
