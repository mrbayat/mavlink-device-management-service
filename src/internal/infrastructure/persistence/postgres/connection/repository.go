package connection

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	domconnection "mavlink-device-management-service/internal/domain/connection"
	dompresence "mavlink-device-management-service/internal/domain/presence"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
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

// List returns a page with endpoint display fields and presence for DM Link + GCS, and the total matching row count.
func (r *ConnectionRepository) List(ctx context.Context, filter domconnection.ListFilter) ([]domconnection.ListItem, int, error) {
	where, filterArgs := connectionListWhere(filter)
	count, err := pg.QueryCount(ctx, r.pool, "SELECT COUNT(*)"+sqlConnectionListFrom+where, filterArgs...)
	if err != nil {
		return nil, 0, err
	}
	q, args := connectionListQuery(filter)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domconnection.ListItem, error) {
		return scanConnectionListItem(row)
	})
	return items, count, err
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

func connectionListWhere(filter domconnection.ListFilter) (string, []any) {
	var b strings.Builder
	args := make([]any, 0, 3)
	n := 1
	and := func(cond string, v any) {
		if b.Len() == 0 {
			b.WriteString(" WHERE ")
		} else {
			b.WriteString(" AND ")
		}
		fmt.Fprintf(&b, cond, n)
		args = append(args, v)
		n++
	}
	if filter.DMLinkID != uuid.Nil {
		and("c.dm_link_id = $%d", filter.DMLinkID)
	}
	if filter.GCSControllerID != uuid.Nil {
		and("c.gcs_controller_id = $%d", filter.GCSControllerID)
	}
	if filter.PresenceStatus != "" {
		and(connectionPresenceStatusExpr+" = $%d", string(filter.PresenceStatus))
	}
	return b.String(), args
}

func connectionListQuery(filter domconnection.ListFilter) (string, []any) {
	where, filterArgs := connectionListWhere(filter)
	n := len(filterArgs)
	q := sqlConnectionListBase + where + fmt.Sprintf(
		" ORDER BY %s ASC, c.created_at ASC, c.id ASC LIMIT $%d OFFSET $%d",
		connectionPresenceSortExpr, n+1, n+2,
	)
	args := append(append([]any{}, filterArgs...), filter.Limit, filter.Offset)
	return q, args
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

type presenceRow struct {
	online         bool
	sessionID      *uuid.UUID
	routerID       *uuid.UUID
	connectedAt    *time.Time
	disconnectedAt *time.Time
	reason         *string
	updatedAt      *time.Time
}

func (p presenceRow) toStatus(endpointType string, endpointID uuid.UUID) *dompresence.EndpointStatus {
	st := &dompresence.EndpointStatus{
		EndpointType:         endpointType,
		EndpointID:           endpointID,
		Online:               p.online,
		CurrentSessionID:     p.sessionID,
		RouterInstanceID:     p.routerID,
		LastConnectedAt:      p.connectedAt,
		LastDisconnectedAt:   p.disconnectedAt,
		LastDisconnectReason: p.reason,
	}
	if p.updatedAt != nil {
		st.UpdatedAt = p.updatedAt.UTC()
	}
	return st
}

func scanConnectionListItem(row pg.RowScanner) (domconnection.ListItem, error) {
	var item domconnection.ListItem
	var dm, gcs presenceRow
	if err := row.Scan(
		&item.ID, &item.DroneID, &item.DMLinkID, &item.GCSControllerID, &item.Status,
		&item.CreatedAt, &item.UpdatedAt,
		&item.DroneDisplayName, &item.DroneType,
		&item.DMLinkDisplayName, &item.DMLinkIdentifierID,
		&item.GCSControllerDisplayName, &item.GCSControllerIdentifierID,
		&dm.online, &dm.sessionID, &dm.routerID, &dm.connectedAt, &dm.disconnectedAt, &dm.reason, &dm.updatedAt,
		&gcs.online, &gcs.sessionID, &gcs.routerID, &gcs.connectedAt, &gcs.disconnectedAt, &gcs.reason, &gcs.updatedAt,
	); err != nil {
		return domconnection.ListItem{}, err
	}
	item.DMLinkPresence = dm.toStatus(dompresence.TypeDMLink, item.DMLinkID)
	item.GCSControllerPresence = gcs.toStatus(dompresence.TypeGCSController, item.GCSControllerID)
	item.PresenceStatus = domconnection.DerivePresenceStatus(dm.online, gcs.online)
	return item, nil
}
