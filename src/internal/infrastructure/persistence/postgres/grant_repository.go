package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/grant"
)

// GrantRepository is the PostgreSQL GrantRepository port.
type GrantRepository struct {
	pool *Pool
}

// NewGrantRepository uses the single existing pool.
func NewGrantRepository(pool *Pool) *GrantRepository {
	return &GrantRepository{pool: pool}
}

// Create inserts one grant. A duplicate pair is a domain conflict.
func (r *GrantRepository) Create(ctx context.Context, g grant.Grant) error {
	_, err := r.pool.exec(ctx, sqlGrantInsert,
		g.ID,
		g.DeviceID,
		g.GCSID,
		g.Mode,
		string(g.Status),
		g.CreatedAt,
		g.UpdatedAt,
		g.DeactivatedAt,
		g.CreatedBy,
		g.UpdatedBy,
		g.DeactivatedBy,
	)
	if isUniqueViolation(err) {
		return domain.ErrGrantConflict
	}
	return err
}

// Update stores activate or deactivate. It does not insert a new row.
func (r *GrantRepository) Update(ctx context.Context, g grant.Grant) error {
	tag, err := r.pool.exec(ctx, sqlGrantUpdate,
		g.ID,
		string(g.Status),
		g.UpdatedAt,
		g.DeactivatedAt,
		g.UpdatedBy,
		g.DeactivatedBy,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrGrantNotFound
	}
	return nil
}

// Get returns one row or ErrGrantNotFound.
func (r *GrantRepository) Get(ctx context.Context, id uuid.UUID) (grant.Grant, error) {
	got, err := scanGrant(r.pool.queryRow(ctx, sqlGrantGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return grant.Grant{}, domain.ErrGrantNotFound
	}
	return got, err
}

// ExistsByIdentity reports whether any grant references the identity as device or GCS.
func (r *GrantRepository) ExistsByIdentity(ctx context.Context, identityID uuid.UUID) (bool, error) {
	var ok bool
	if err := r.pool.queryRow(ctx, sqlGrantExistsByIdentity, identityID).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

// ListAll returns every grant ordered by device then gcs.
func (r *GrantRepository) ListAll(ctx context.Context) ([]grant.Grant, error) {
	rows, err := r.pool.query(ctx, sqlGrantListAll)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (grant.Grant, error) {
		return scanGrant(row)
	})
}

// List returns a page ordered by created_at then id.
func (r *GrantRepository) List(ctx context.Context, filter grant.ListFilter) ([]grant.Grant, error) {
	q, args := grantListQuery(filter)
	rows, err := r.pool.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (grant.Grant, error) {
		return scanGrant(row)
	})
}

func grantListQuery(filter grant.ListFilter) (string, []any) {
	conds := make([]string, 0, 3)
	args := make([]any, 0, 5)
	eq := func(col string, v any) {
		args = append(args, v)
		conds = append(conds, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	if filter.DeviceID != uuid.Nil {
		eq("g.device_id", filter.DeviceID)
	}
	if filter.GCSID != uuid.Nil {
		eq("g.gcs_id", filter.GCSID)
	}
	if filter.Status != "" {
		eq("g.status", string(filter.Status))
	}

	var b strings.Builder
	b.WriteString(sqlGrantList)
	if len(conds) > 0 {
		b.WriteString(" WHERE ")
		b.WriteString(strings.Join(conds, " AND "))
	}
	fmt.Fprintf(&b, " ORDER BY g.created_at ASC, g.id ASC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, filter.Limit, filter.Offset)
	return b.String(), args
}

func scanGrant(row rowScanner) (grant.Grant, error) {
	var g grant.Grant
	if err := row.Scan(
		&g.ID, &g.DeviceID, &g.GCSID, &g.Mode, &g.Status,
		&g.CreatedAt, &g.UpdatedAt, &g.DeactivatedAt, &g.CreatedBy, &g.UpdatedBy, &g.DeactivatedBy,
		&g.DeviceName, &g.GCSName,
	); err != nil {
		return grant.Grant{}, err
	}
	g.CreatedAt = g.CreatedAt.UTC()
	g.UpdatedAt = g.UpdatedAt.UTC()
	g.DeactivatedAt = utcPtr(g.DeactivatedAt)
	return g, nil
}
