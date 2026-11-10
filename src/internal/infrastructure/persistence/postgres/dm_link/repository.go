package dmlink

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	dompresence "mavlink-device-management-service/internal/domain/presence"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
)

// DMLinkRepository is the PostgreSQL DMLinkRepository port.
type DMLinkRepository struct {
	pool *pg.Pool
}

// NewDMLinkRepository uses the single existing pool.
func NewDMLinkRepository(pool *pg.Pool) *DMLinkRepository {
	return &DMLinkRepository{pool: pool}
}

// clientLinkRow is the persisted client_link JSON. Baud is config-only and never stored.
type clientLinkRow struct {
	Mode   string `json:"mode"`
	Device string `json:"device"`
}

func marshalClientLink(link domdmlink.ClientLink) ([]byte, error) {
	return json.Marshal(clientLinkRow{
		Mode:   strings.TrimSpace(link.Mode),
		Device: strings.TrimSpace(link.Device),
	})
}

func unmarshalClientLink(raw []byte) (domdmlink.ClientLink, error) {
	var row clientLinkRow
	if err := json.Unmarshal(raw, &row); err != nil {
		return domdmlink.ClientLink{}, err
	}
	return domdmlink.ClientLink{
		Mode:   strings.TrimSpace(row.Mode),
		Device: strings.TrimSpace(row.Device),
	}, nil
}

// Create inserts one DM Link with sealed certificate material.
func (r *DMLinkRepository) Create(ctx context.Context, link domdmlink.Link, materialEnc []byte, encKeyID string) error {
	clientLinkRaw, err := marshalClientLink(link.ClientLink)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, sqlDMLinkInsert,
		link.ID,
		link.IdentifierID,
		link.DisplayName,
		link.Description,
		clientLinkRaw,
		string(link.Status),
		materialEnc,
		encKeyID,
		link.Fingerprint,
		link.NotBefore,
		link.NotAfter,
		link.CreatedAt,
		link.UpdatedAt,
		link.DeactivatedAt,
		link.DeletedAt,
		link.CreatedBy,
		link.UpdatedBy,
		link.DeactivatedBy,
		link.DeletedBy,
	)
	if pg.IsUniqueViolation(err) {
		return domain.ErrDMLinkConflict
	}
	return err
}

// Update stores field edits, activate/deactivate, or soft-delete. Sealed material is untouched.
func (r *DMLinkRepository) Update(ctx context.Context, link domdmlink.Link) error {
	tag, err := r.pool.Exec(ctx, sqlDMLinkUpdate,
		link.ID,
		link.DisplayName,
		link.Description,
		string(link.Status),
		link.UpdatedAt,
		link.DeactivatedAt,
		link.DeletedAt,
		link.UpdatedBy,
		link.DeactivatedBy,
		link.DeletedBy,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrDMLinkNotFound
	}
	return nil
}

// Get returns one DM Link without sealed material, or ErrDMLinkNotFound.
func (r *DMLinkRepository) Get(ctx context.Context, id uuid.UUID) (domdmlink.Link, error) {
	got, err := scanDMLink(r.pool.QueryRow(ctx, sqlDMLinkGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domdmlink.Link{}, domain.ErrDMLinkNotFound
	}
	return got, err
}

// GetMaterial returns one DM Link with sealed material bytes, or ErrDMLinkNotFound.
func (r *DMLinkRepository) GetMaterial(ctx context.Context, id uuid.UUID) (domdmlink.Link, []byte, string, error) {
	link, materialEnc, encKeyID, err := scanDMLinkMaterial(r.pool.QueryRow(ctx, sqlDMLinkGetMaterial, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domdmlink.Link{}, nil, "", domain.ErrDMLinkNotFound
	}
	return link, materialEnc, encKeyID, err
}

// List returns a page with presence status, online-first then created_at/id, and the total matching row count.
func (r *DMLinkRepository) List(ctx context.Context, filter domdmlink.ListFilter) ([]domdmlink.Link, int, error) {
	where, filterArgs := dmLinkListWhere(filter)
	count, err := pg.QueryCount(ctx, r.pool,
		"SELECT COUNT(*) FROM dm_links LEFT JOIN presence_endpoint_status pes ON pes.endpoint_id = dm_links.id AND pes.endpoint_type = 'dm_link' WHERE dm_links.deleted_at IS NULL"+where,
		filterArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	q, args := dmLinkListQuery(filter)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domdmlink.Link, error) {
		return scanDMLinkWithPresence(row)
	})
	return items, count, err
}

// ListAll returns every non-deleted DM Link ordered by id for policy snapshots.
func (r *DMLinkRepository) ListAll(ctx context.Context) ([]domdmlink.Link, error) {
	rows, err := r.pool.Query(ctx, sqlDMLinkListAll)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domdmlink.Link, error) {
		return scanDMLink(row)
	})
}

func dmLinkListWhere(filter domdmlink.ListFilter) (string, []any) {
	var b strings.Builder
	args := make([]any, 0, 6)
	n := 1
	and := func(cond string, v any) {
		b.WriteString(" AND ")
		fmt.Fprintf(&b, cond, n)
		args = append(args, v)
		n++
	}
	if filter.Status != "" {
		and("dm_links.status = $%d", string(filter.Status))
	}
	if filter.DisplayName != "" {
		and(`dm_links.display_name LIKE $%d ESCAPE '\'`, pg.LikeContains(filter.DisplayName))
	}
	if filter.IdentifierID > 0 {
		and("dm_links.identifier_id = $%d", filter.IdentifierID)
	}
	if filter.Online != nil {
		if *filter.Online {
			and("pes.online = $%d", true)
		} else {
			and("COALESCE(pes.online, FALSE) = $%d", false)
		}
	}
	return b.String(), args
}

func dmLinkListQuery(filter domdmlink.ListFilter) (string, []any) {
	where, filterArgs := dmLinkListWhere(filter)
	n := len(filterArgs)
	q := sqlDMLinkListWithPresence + where + fmt.Sprintf(
		" ORDER BY COALESCE(pes.online, FALSE) DESC, dm_links.created_at ASC, dm_links.id ASC LIMIT $%d OFFSET $%d",
		n+1, n+2,
	)
	args := append(append([]any{}, filterArgs...), filter.Limit, filter.Offset)
	return q, args
}

func scanDMLink(row pg.RowScanner) (domdmlink.Link, error) {
	var (
		link          domdmlink.Link
		clientLinkRaw []byte
	)
	if err := row.Scan(
		&link.ID, &link.IdentifierID, &link.DisplayName, &link.Description, &clientLinkRaw, &link.Status,
		&link.Fingerprint, &link.NotBefore, &link.NotAfter,
		&link.CreatedAt, &link.UpdatedAt, &link.DeactivatedAt, &link.DeletedAt,
		&link.CreatedBy, &link.UpdatedBy, &link.DeactivatedBy, &link.DeletedBy,
	); err != nil {
		return domdmlink.Link{}, err
	}
	clientLink, err := unmarshalClientLink(clientLinkRaw)
	if err != nil {
		return domdmlink.Link{}, err
	}
	link.ClientLink = clientLink
	return link, nil
}

func scanDMLinkWithPresence(row pg.RowScanner) (domdmlink.Link, error) {
	var (
		link                 domdmlink.Link
		clientLinkRaw        []byte
		online               bool
		currentSessionID     *uuid.UUID
		routerInstanceID     *uuid.UUID
		lastConnectedAt      *time.Time
		lastDisconnectedAt   *time.Time
		lastDisconnectReason *string
		presenceUpdatedAt    *time.Time
	)
	if err := row.Scan(
		&link.ID, &link.IdentifierID, &link.DisplayName, &link.Description, &clientLinkRaw, &link.Status,
		&link.Fingerprint, &link.NotBefore, &link.NotAfter,
		&link.CreatedAt, &link.UpdatedAt, &link.DeactivatedAt, &link.DeletedAt,
		&link.CreatedBy, &link.UpdatedBy, &link.DeactivatedBy, &link.DeletedBy,
		&online,
		&currentSessionID,
		&routerInstanceID,
		&lastConnectedAt,
		&lastDisconnectedAt,
		&lastDisconnectReason,
		&presenceUpdatedAt,
	); err != nil {
		return domdmlink.Link{}, err
	}
	clientLink, err := unmarshalClientLink(clientLinkRaw)
	if err != nil {
		return domdmlink.Link{}, err
	}
	link.ClientLink = clientLink
	st := &dompresence.EndpointStatus{
		EndpointType:         dompresence.TypeDMLink,
		EndpointID:           link.ID,
		Online:               online,
		CurrentSessionID:     currentSessionID,
		RouterInstanceID:     routerInstanceID,
		LastConnectedAt:      lastConnectedAt,
		LastDisconnectedAt:   lastDisconnectedAt,
		LastDisconnectReason: lastDisconnectReason,
	}
	if presenceUpdatedAt != nil {
		st.UpdatedAt = presenceUpdatedAt.UTC()
	}
	link.Presence = st
	return link, nil
}

func scanDMLinkMaterial(row pg.RowScanner) (domdmlink.Link, []byte, string, error) {
	var (
		link          domdmlink.Link
		clientLinkRaw []byte
		materialEnc   []byte
		encKeyID      string
	)
	if err := row.Scan(
		&link.ID, &link.IdentifierID, &link.DisplayName, &link.Description, &clientLinkRaw, &link.Status,
		&link.Fingerprint, &link.NotBefore, &link.NotAfter,
		&link.CreatedAt, &link.UpdatedAt, &link.DeactivatedAt, &link.DeletedAt,
		&link.CreatedBy, &link.UpdatedBy, &link.DeactivatedBy, &link.DeletedBy,
		&materialEnc, &encKeyID,
	); err != nil {
		return domdmlink.Link{}, nil, "", err
	}
	clientLink, err := unmarshalClientLink(clientLinkRaw)
	if err != nil {
		return domdmlink.Link{}, nil, "", err
	}
	link.ClientLink = clientLink
	return link, materialEnc, encKeyID, nil
}
