package presence

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	dompresence "mavlink-device-management-service/internal/domain/presence"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
)

// PresenceEventInboxRepository is the PostgreSQL PresenceEventInbox port.
type PresenceEventInboxRepository struct {
	pool *pg.Pool
}

// NewPresenceEventInboxRepository uses the single existing pool.
func NewPresenceEventInboxRepository(pool *pg.Pool) *PresenceEventInboxRepository {
	return &PresenceEventInboxRepository{pool: pool}
}

// TryInsert records eventID when unseen.
func (r *PresenceEventInboxRepository) TryInsert(ctx context.Context, eventID uuid.UUID, receivedAt time.Time) (bool, error) {
	tag, err := r.pool.Exec(ctx, sqlPresenceInboxInsert, eventID, receivedAt.UTC())
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// PresenceConnectionRepository is the PostgreSQL PresenceConnectionRepository port.
type PresenceConnectionRepository struct {
	pool *pg.Pool
}

// NewPresenceConnectionRepository uses the single existing pool.
func NewPresenceConnectionRepository(pool *pg.Pool) *PresenceConnectionRepository {
	return &PresenceConnectionRepository{pool: pool}
}

// Create inserts one open presence interval.
func (r *PresenceConnectionRepository) Create(ctx context.Context, row dompresence.Connection) error {
	_, err := r.pool.Exec(ctx, sqlPresenceConnectionInsert,
		row.SessionID,
		row.EndpointType,
		row.EndpointID,
		row.RouterInstanceID,
		row.ConnectedAt.UTC(),
		row.DisconnectedAt,
		row.DisconnectReason,
		row.ConnectedEventID,
		row.DisconnectedEventID,
		row.CreatedAt.UTC(),
		row.UpdatedAt.UTC(),
	)
	return err
}

// GetBySessionID returns one row or ErrPresenceConnectionNotFound.
func (r *PresenceConnectionRepository) GetBySessionID(ctx context.Context, sessionID uuid.UUID) (dompresence.Connection, error) {
	return scanPresenceConnection(r.pool.QueryRow(ctx, sqlPresenceConnectionGetBySession, sessionID))
}

// GetOpenByEndpoint locks and returns the open row for the endpoint, if any.
func (r *PresenceConnectionRepository) GetOpenByEndpoint(ctx context.Context, endpointType string, endpointID uuid.UUID) (dompresence.Connection, error) {
	return scanPresenceConnection(r.pool.QueryRow(ctx, sqlPresenceConnectionGetOpenByEndpoint, endpointType, endpointID))
}

// ListOpenOlderThan returns open intervals connected at or before olderThan.
func (r *PresenceConnectionRepository) ListOpenOlderThan(ctx context.Context, olderThan time.Time, limit int) ([]dompresence.Connection, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, sqlPresenceConnectionListOpenOlderThan, olderThan.UTC(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]dompresence.Connection, 0, limit)
	for rows.Next() {
		c, err := scanPresenceConnection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Close sets disconnect fields when the row is still open.
func (r *PresenceConnectionRepository) Close(
	ctx context.Context,
	sessionID uuid.UUID,
	disconnectedAt time.Time,
	reason string,
	disconnectedEventID uuid.UUID,
) error {
	var eventID any
	if disconnectedEventID != uuid.Nil {
		eventID = disconnectedEventID
	}
	tag, err := r.pool.Exec(ctx, sqlPresenceConnectionClose, sessionID, disconnectedAt.UTC(), reason, eventID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrPresenceConnectionNotFound
	}
	return nil
}

// PresenceEndpointStatusRepository upserts presence_endpoint_status.
type PresenceEndpointStatusRepository struct {
	pool *pg.Pool
}

// NewPresenceEndpointStatusRepository uses the single existing pool.
func NewPresenceEndpointStatusRepository(pool *pg.Pool) *PresenceEndpointStatusRepository {
	return &PresenceEndpointStatusRepository{pool: pool}
}

// MarkOnline promotes the endpoint to online with the new session.
func (r *PresenceEndpointStatusRepository) MarkOnline(
	ctx context.Context,
	endpointType string,
	endpointID, sessionID, routerInstanceID uuid.UUID,
	connectedAt time.Time,
) error {
	now := time.Now().UTC()
	status := dompresence.EndpointStatus{
		EndpointType:     endpointType,
		EndpointID:       endpointID,
		Online:           true,
		CurrentSessionID: &sessionID,
		RouterInstanceID: &routerInstanceID,
		LastConnectedAt:  ptrTime(connectedAt.UTC()),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := status.Validate(); err != nil {
		return err
	}
	_, err := r.pool.Exec(ctx, sqlPresenceEndpointStatusMarkOnline,
		endpointType,
		endpointID,
		sessionID,
		routerInstanceID,
		connectedAt.UTC(),
		now,
	)
	return err
}

// MarkOfflineIfSession sets offline when the row is still on sessionID (or inserts offline).
func (r *PresenceEndpointStatusRepository) MarkOfflineIfSession(
	ctx context.Context,
	endpointType string,
	endpointID, sessionID, routerInstanceID uuid.UUID,
	disconnectedAt time.Time,
	reason string,
) (bool, error) {
	now := time.Now().UTC()
	reasonCopy := reason
	status := dompresence.EndpointStatus{
		EndpointType:         endpointType,
		EndpointID:           endpointID,
		Online:               false,
		RouterInstanceID:     &routerInstanceID,
		LastDisconnectedAt:   ptrTime(disconnectedAt.UTC()),
		LastDisconnectReason: &reasonCopy,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	if err := status.Validate(); err != nil {
		return false, err
	}
	tag, err := r.pool.Exec(ctx, sqlPresenceEndpointStatusMarkOfflineIfSession,
		endpointType,
		endpointID,
		routerInstanceID,
		disconnectedAt.UTC(),
		reason,
		now,
		sessionID,
	)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func ptrTime(t time.Time) *time.Time { return &t }

func scanPresenceConnection(row pg.RowScanner) (dompresence.Connection, error) {
	var c dompresence.Connection
	err := row.Scan(
		&c.SessionID,
		&c.EndpointType,
		&c.EndpointID,
		&c.RouterInstanceID,
		&c.ConnectedAt,
		&c.DisconnectedAt,
		&c.DisconnectReason,
		&c.ConnectedEventID,
		&c.DisconnectedEventID,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return dompresence.Connection{}, domain.ErrPresenceConnectionNotFound
	}
	if err != nil {
		return dompresence.Connection{}, err
	}
	c.ConnectedAt = c.ConnectedAt.UTC()
	c.CreatedAt = c.CreatedAt.UTC()
	c.UpdatedAt = c.UpdatedAt.UTC()
	if c.DisconnectedAt != nil {
		u := c.DisconnectedAt.UTC()
		c.DisconnectedAt = &u
	}
	return c, nil
}
