package drone

import (
	"context"
	"errors"
	"fmt"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	domdrone "mavlink-device-management-service/internal/domain/drone"
)

// DroneRepository is the PostgreSQL DroneRepository port.
type DroneRepository struct {
	pool *pg.Pool
}

// NewDroneRepository uses the single existing pool.
func NewDroneRepository(pool *pg.Pool) *DroneRepository {
	return &DroneRepository{pool: pool}
}

// Create inserts one active domdrone.
func (r *DroneRepository) Create(ctx context.Context, d domdrone.Drone) error {
	_, err := r.pool.Exec(ctx, sqlDroneInsert,
		d.ID,
		d.DisplayName,
		d.Type,
		d.Description,
		string(d.Status),
		d.CreatedAt,
		d.UpdatedAt,
		d.DeactivatedAt,
		d.DeletedAt,
		d.CreatedBy,
		d.UpdatedBy,
		d.DeactivatedBy,
		d.DeletedBy,
	)
	if pg.IsForeignKeyViolation(err) {
		return domain.ErrInvalidDroneType
	}
	return err
}

// Update stores field edits, activate/deactivate, or soft-delete. It does not insert a new row.
func (r *DroneRepository) Update(ctx context.Context, d domdrone.Drone) error {
	tag, err := r.pool.Exec(ctx, sqlDroneUpdate,
		d.ID,
		d.DisplayName,
		d.Type,
		d.Description,
		string(d.Status),
		d.UpdatedAt,
		d.DeactivatedAt,
		d.DeletedAt,
		d.UpdatedBy,
		d.DeactivatedBy,
		d.DeletedBy,
	)
	if pg.IsForeignKeyViolation(err) {
		return domain.ErrInvalidDroneType
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrDroneNotFound
	}
	return nil
}

// Get returns one row or ErrDroneNotFound.
func (r *DroneRepository) Get(ctx context.Context, id uuid.UUID) (domdrone.Drone, error) {
	got, err := scanDrone(r.pool.QueryRow(ctx, sqlDroneGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domdrone.Drone{}, domain.ErrDroneNotFound
	}
	return got, err
}

// List returns a page ordered by created_at then id and the total matching row count.
func (r *DroneRepository) List(ctx context.Context, filter domdrone.ListFilter) ([]domdrone.Drone, int, error) {
	where, filterArgs := droneListWhere(filter)
	count, err := pg.QueryCount(ctx, r.pool, "SELECT COUNT(*) FROM drones WHERE deleted_at IS NULL"+where, filterArgs...)
	if err != nil {
		return nil, 0, err
	}
	q, args := droneListQuery(filter)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domdrone.Drone, error) {
		return scanDrone(row)
	})
	return items, count, err
}

func droneListWhere(filter domdrone.ListFilter) (string, []any) {
	var b strings.Builder
	args := make([]any, 0, 5)
	n := 1
	and := func(cond string, v any) {
		b.WriteString(" AND ")
		fmt.Fprintf(&b, cond, n)
		args = append(args, v)
		n++
	}
	if filter.Type != "" {
		and("drone_type = $%d", filter.Type)
	}
	if filter.Status != "" {
		and("status = $%d", string(filter.Status))
	}
	if filter.DisplayName != "" {
		and(`display_name LIKE $%d ESCAPE '\'`, pg.LikeContains(filter.DisplayName))
	}
	return b.String(), args
}

func droneListQuery(filter domdrone.ListFilter) (string, []any) {
	where, filterArgs := droneListWhere(filter)
	n := len(filterArgs)
	q := sqlDroneList + where + fmt.Sprintf(" ORDER BY created_at ASC, id ASC LIMIT $%d OFFSET $%d", n+1, n+2)
	args := append(append([]any{}, filterArgs...), filter.Limit, filter.Offset)
	return q, args
}

func scanDrone(row pg.RowScanner) (domdrone.Drone, error) {
	var d domdrone.Drone
	if err := row.Scan(
		&d.ID, &d.DisplayName, &d.Type, &d.Description, &d.Status,
		&d.CreatedAt, &d.UpdatedAt, &d.DeactivatedAt, &d.DeletedAt,
		&d.CreatedBy, &d.UpdatedBy, &d.DeactivatedBy, &d.DeletedBy,
	); err != nil {
		return domdrone.Drone{}, err
	}
	return d, nil
}
