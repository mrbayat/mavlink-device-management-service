package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/connection"
)

// ConnectionRepository is the PostgreSQL ConnectionRepository port.
type ConnectionRepository struct {
	pool *Pool
}

// NewConnectionRepository uses the single existing pool.
func NewConnectionRepository(pool *Pool) *ConnectionRepository {
	return &ConnectionRepository{pool: pool}
}

// Create inserts one active connection.
func (r *ConnectionRepository) Create(ctx context.Context, c connection.Connection) error {
	_, err := r.pool.exec(ctx, sqlConnectionInsert,
		c.ID,
		c.Description,
		c.DroneID,
		c.DMLinkID,
		c.GCSControllerID,
		string(c.Status),
		c.CreatedAt,
		c.UpdatedAt,
		c.DeactivatedAt,
		c.CreatedBy,
		c.UpdatedBy,
		c.DeactivatedBy,
	)
	if isUniqueViolation(err) {
		return domain.ErrConnectionConflict
	}
	return err
}

// Update stores field edits or activate/deactivate.
func (r *ConnectionRepository) Update(ctx context.Context, c connection.Connection) error {
	tag, err := r.pool.exec(ctx, sqlConnectionUpdate,
		c.ID,
		c.Description,
		c.DroneID,
		c.DMLinkID,
		c.GCSControllerID,
		string(c.Status),
		c.UpdatedAt,
		c.DeactivatedAt,
		c.UpdatedBy,
		c.DeactivatedBy,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrConnectionConflict
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrConnectionNotFound
	}
	return nil
}

// Get returns one connection by id, or ErrConnectionNotFound.
func (r *ConnectionRepository) Get(ctx context.Context, id uuid.UUID) (connection.Connection, error) {
	got, err := scanConnection(r.pool.queryRow(ctx, sqlConnectionGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return connection.Connection{}, domain.ErrConnectionNotFound
	}
	return got, err
}

// List returns a page ordered by created_at then id, with endpoint display fields.
func (r *ConnectionRepository) List(ctx context.Context, filter connection.ListFilter) ([]connection.ListItem, error) {
	rows, err := r.pool.query(ctx, sqlConnectionList, filter.Limit, filter.Offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (connection.ListItem, error) {
		return scanConnectionListItem(row)
	})
}

// ListAll returns every connection ordered by dm_link then gcs for policy snapshots.
func (r *ConnectionRepository) ListAll(ctx context.Context) ([]connection.Connection, error) {
	rows, err := r.pool.query(ctx, sqlConnectionListAll)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (connection.Connection, error) {
		return scanConnection(row)
	})
}

func scanConnection(row rowScanner) (connection.Connection, error) {
	var c connection.Connection
	if err := row.Scan(
		&c.ID, &c.Description, &c.DroneID, &c.DMLinkID, &c.GCSControllerID, &c.Status,
		&c.CreatedAt, &c.UpdatedAt, &c.DeactivatedAt,
		&c.CreatedBy, &c.UpdatedBy, &c.DeactivatedBy,
	); err != nil {
		return connection.Connection{}, err
	}
	return c, nil
}

func scanConnectionListItem(row rowScanner) (connection.ListItem, error) {
	var item connection.ListItem
	if err := row.Scan(
		&item.ID, &item.DroneID, &item.DMLinkID, &item.GCSControllerID, &item.Status,
		&item.CreatedAt, &item.UpdatedAt,
		&item.DroneDisplayName, &item.DroneType,
		&item.DMLinkDisplayName, &item.DMLinkIdentifierID,
		&item.GCSControllerDisplayName, &item.GCSControllerIdentifierID,
	); err != nil {
		return connection.ListItem{}, err
	}
	return item, nil
}
