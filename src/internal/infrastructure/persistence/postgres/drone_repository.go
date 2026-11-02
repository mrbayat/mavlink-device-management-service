package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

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
		d.DeletedAt,
		d.CreatedBy,
		d.UpdatedBy,
		d.DeactivatedBy,
		d.DeletedBy,
	)
	if isForeignKeyViolation(err) {
		return domain.ErrInvalidDroneType
	}
	return err
}

// Update stores field edits, activate/deactivate, or soft-delete. It does not insert a new row.
func (r *DroneRepository) Update(ctx context.Context, d drone.Drone) error {
	tag, err := r.pool.exec(ctx, sqlDroneUpdate,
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
	if isForeignKeyViolation(err) {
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
func (r *DroneRepository) Get(ctx context.Context, id uuid.UUID) (drone.Drone, error) {
	got, err := scanDrone(r.pool.queryRow(ctx, sqlDroneGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return drone.Drone{}, domain.ErrDroneNotFound
	}
	return got, err
}

// List returns a page ordered by created_at then id.
func (r *DroneRepository) List(ctx context.Context, filter drone.ListFilter) ([]drone.Drone, error) {
	q, args := droneListQuery(filter)
	rows, err := r.pool.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (drone.Drone, error) {
		return scanDrone(row)
	})
}

func droneListQuery(filter drone.ListFilter) (string, []any) {
	var b strings.Builder
	b.WriteString(sqlDroneList)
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
		and(`display_name LIKE $%d ESCAPE '\'`, likeContains(filter.DisplayName))
	}
	fmt.Fprintf(&b, " ORDER BY created_at ASC, id ASC LIMIT $%d OFFSET $%d", n, n+1)
	args = append(args, filter.Limit, filter.Offset)
	return b.String(), args
}

func scanDrone(row rowScanner) (drone.Drone, error) {
	var d drone.Drone
	if err := row.Scan(
		&d.ID, &d.DisplayName, &d.Type, &d.Description, &d.Status,
		&d.CreatedAt, &d.UpdatedAt, &d.DeactivatedAt, &d.DeletedAt,
		&d.CreatedBy, &d.UpdatedBy, &d.DeactivatedBy, &d.DeletedBy,
	); err != nil {
		return drone.Drone{}, err
	}
	return d, nil
}
