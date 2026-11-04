package connection

import (
	"context"
	"errors"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	domconnection "mavlink-device-management-service/internal/domain/connection"
)

// ConnectionRepository is the PostgreSQL ConnectionRepository port.
type ConnectionRepository struct {
	pool *pg.Pool
}

// NewConnectionRepository uses the single existing pool.
func NewConnectionRepository(pool *pg.Pool) *ConnectionRepository {
	return &ConnectionRepository{pool: pool}
}

// Create inserts one active domconnection.
func (r *ConnectionRepository) Create(ctx context.Context, c domconnection.Connection) error {
	_, err := r.pool.Exec(ctx, sqlConnectionInsert,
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
	if pg.IsUniqueViolation(err) {
		return domain.ErrConnectionConflict
	}
	return err
}

// Update stores field edits or activate/deactivate.
func (r *ConnectionRepository) Update(ctx context.Context, c domconnection.Connection) error {
	tag, err := r.pool.Exec(ctx, sqlConnectionUpdate,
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
		if pg.IsUniqueViolation(err) {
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
func (r *ConnectionRepository) Get(ctx context.Context, id uuid.UUID) (domconnection.Connection, error) {
	got, err := scanConnection(r.pool.QueryRow(ctx, sqlConnectionGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domconnection.Connection{}, domain.ErrConnectionNotFound
	}
	return got, err
}

// List returns a page ordered by created_at then id, with endpoint display fields.
func (r *ConnectionRepository) List(ctx context.Context, filter domconnection.ListFilter) ([]domconnection.ListItem, error) {
	rows, err := r.pool.Query(ctx, sqlConnectionList, filter.Limit, filter.Offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domconnection.ListItem, error) {
		return scanConnectionListItem(row)
	})
}

// ListAll returns every connection ordered by dm_link then gcs for policy snapshots.
func (r *ConnectionRepository) ListAll(ctx context.Context) ([]domconnection.Connection, error) {
	rows, err := r.pool.Query(ctx, sqlConnectionListAll)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domconnection.Connection, error) {
		return scanConnection(row)
	})
}

func scanConnection(row pg.RowScanner) (domconnection.Connection, error) {
	var c domconnection.Connection
	if err := row.Scan(
		&c.ID, &c.Description, &c.DroneID, &c.DMLinkID, &c.GCSControllerID, &c.Status,
		&c.CreatedAt, &c.UpdatedAt, &c.DeactivatedAt,
		&c.CreatedBy, &c.UpdatedBy, &c.DeactivatedBy,
	); err != nil {
		return domconnection.Connection{}, err
	}
	return c, nil
}

func scanConnectionListItem(row pg.RowScanner) (domconnection.ListItem, error) {
	var item domconnection.ListItem
	if err := row.Scan(
		&item.ID, &item.DroneID, &item.DMLinkID, &item.GCSControllerID, &item.Status,
		&item.CreatedAt, &item.UpdatedAt,
		&item.DroneDisplayName, &item.DroneType,
		&item.DMLinkDisplayName, &item.DMLinkIdentifierID,
		&item.GCSControllerDisplayName, &item.GCSControllerIdentifierID,
	); err != nil {
		return domconnection.ListItem{}, err
	}
	return item, nil
}
