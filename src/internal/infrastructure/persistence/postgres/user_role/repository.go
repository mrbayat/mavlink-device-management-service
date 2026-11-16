package userrole

import (
	"context"

	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain/user"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
)

// UserRoleRepository is the PostgreSQL UserRoleRepository port.
type UserRoleRepository struct {
	pool *pg.Pool
}

// NewUserRoleRepository uses the single existing pool.
func NewUserRoleRepository(pool *pg.Pool) *UserRoleRepository {
	return &UserRoleRepository{pool: pool}
}

// ListAssignable returns assignable catalog roles ordered by name.
func (r *UserRoleRepository) ListAssignable(ctx context.Context) ([]user.CatalogRole, error) {
	rows, err := r.pool.Query(ctx, sqlUserRoleListAssignable)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (user.CatalogRole, error) {
		return scanCatalogRole(row)
	})
}

func scanCatalogRole(row pg.RowScanner) (user.CatalogRole, error) {
	var (
		name        string
		description string
		assignable  bool
	)
	if err := row.Scan(&name, &description, &assignable); err != nil {
		return user.CatalogRole{}, err
	}
	return user.CatalogRole{
		Name:        user.Role(name),
		Description: description,
		Assignable:  assignable,
	}, nil
}
