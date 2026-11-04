package dmlink

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
)

// DMLinkRepository is the PostgreSQL DMLinkRepository port.
type DMLinkRepository struct {
	pool *pg.Pool
}

// NewDMLinkRepository uses the single existing pool.
func NewDMLinkRepository(pool *pg.Pool) *DMLinkRepository {
	return &DMLinkRepository{pool: pool}
}

// Create inserts one DM Link with sealed certificate material.
func (r *DMLinkRepository) Create(ctx context.Context, link domdmlink.Link, materialEnc []byte, encKeyID string) error {
	clientLinkRaw, err := json.Marshal(link.ClientLink)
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

// List returns a page ordered by created_at then id. Sealed material is not loaded.
func (r *DMLinkRepository) List(ctx context.Context, filter domdmlink.ListFilter) ([]domdmlink.Link, error) {
	q, args := dmLinkListQuery(filter)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domdmlink.Link, error) {
		return scanDMLink(row)
	})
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

func dmLinkListQuery(filter domdmlink.ListFilter) (string, []any) {
	var b strings.Builder
	b.WriteString(sqlDMLinkList)
	args := make([]any, 0, 5)
	n := 1
	and := func(cond string, v any) {
		b.WriteString(" AND ")
		fmt.Fprintf(&b, cond, n)
		args = append(args, v)
		n++
	}
	if filter.Status != "" {
		and("status = $%d", string(filter.Status))
	}
	if filter.DisplayName != "" {
		and(`display_name LIKE $%d ESCAPE '\'`, pg.LikeContains(filter.DisplayName))
	}
	if filter.IdentifierID > 0 {
		and("identifier_id = $%d", filter.IdentifierID)
	}
	fmt.Fprintf(&b, " ORDER BY created_at ASC, id ASC LIMIT $%d OFFSET $%d", n, n+1)
	args = append(args, filter.Limit, filter.Offset)
	return b.String(), args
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
	if err := json.Unmarshal(clientLinkRaw, &link.ClientLink); err != nil {
		return domdmlink.Link{}, err
	}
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
	if err := json.Unmarshal(clientLinkRaw, &link.ClientLink); err != nil {
		return domdmlink.Link{}, nil, "", err
	}
	return link, materialEnc, encKeyID, nil
}
