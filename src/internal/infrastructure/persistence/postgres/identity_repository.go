package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/identity"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

// IdentityRepository is the PostgreSQL IdentityRepository port.
type IdentityRepository struct {
	pool *Pool
}

// NewIdentityRepository uses the single existing pool.
func NewIdentityRepository(pool *Pool) *IdentityRepository {
	return &IdentityRepository{pool: pool}
}

// Create inserts one active identity. A duplicate fingerprint is a domain conflict.
func (r *IdentityRepository) Create(ctx context.Context, id identity.Identity) error {
	_, err := r.pool.exec(ctx, sqlIdentityInsert,
		id.ID,
		string(id.Role),
		nullableFingerprint(id.Fingerprint),
		string(id.Status),
		id.DisplayName,
		id.Description,
		id.CreatedAt,
		id.UpdatedAt,
		id.DeactivatedAt,
		id.CreatedBy,
		id.UpdatedBy,
		id.DeactivatedBy,
	)
	if isUniqueViolation(err) {
		return domain.ErrFingerprintConflict
	}
	return err
}

// Update stores fingerprint and status. It does not insert a new row.
func (r *IdentityRepository) Update(ctx context.Context, id identity.Identity) error {
	tag, err := r.pool.exec(ctx, sqlIdentityUpdate,
		id.ID,
		nullableFingerprint(id.Fingerprint),
		string(id.Status),
		id.UpdatedAt,
		id.DeactivatedAt,
		id.UpdatedBy,
		id.DeactivatedBy,
	)
	if isUniqueViolation(err) {
		return domain.ErrFingerprintConflict
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrIdentityNotFound
	}
	return nil
}

// Get returns one row or ErrIdentityNotFound.
func (r *IdentityRepository) Get(ctx context.Context, id uuid.UUID) (identity.Identity, error) {
	got, err := scanIdentity(r.pool.queryRow(ctx, sqlIdentityGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.Identity{}, domain.ErrIdentityNotFound
	}
	return got, err
}

// Delete permanently removes one identity row.
func (r *IdentityRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.exec(ctx, sqlIdentityDelete, id)
	if isForeignKeyViolation(err) {
		return domain.ErrIdentityHasGrants
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrIdentityNotFound
	}
	return nil
}

// ListAll returns every identity ordered by id. It is used inside a policy snapshot transaction.
func (r *IdentityRepository) ListAll(ctx context.Context) ([]identity.Identity, error) {
	rows, err := r.pool.query(ctx, sqlIdentityListAll)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (identity.Identity, error) {
		return scanIdentity(row)
	})
}

// List returns a page ordered by created_at then id.
func (r *IdentityRepository) List(ctx context.Context, filter identity.ListFilter) ([]identity.Identity, error) {
	q, args := listQuery(filter)
	rows, err := r.pool.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (identity.Identity, error) {
		return scanIdentity(row)
	})
}

func listQuery(filter identity.ListFilter) (string, []any) {
	var b strings.Builder
	b.WriteString(sqlIdentityList)
	args := make([]any, 0, 5)
	n := 1
	and := func(cond string, v any) {
		if n == 1 {
			b.WriteString(" WHERE ")
		} else {
			b.WriteString(" AND ")
		}
		fmt.Fprintf(&b, cond, n)
		args = append(args, v)
		n++
	}
	if filter.Role != "" {
		and("role = $%d", string(filter.Role))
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

func likeContains(s string) string {
	var b strings.Builder
	b.WriteByte('%')
	for _, r := range s {
		if r == '\\' || r == '%' || r == '_' {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('%')
	return b.String()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanIdentity(row rowScanner) (identity.Identity, error) {
	var id identity.Identity
	var fp *string
	if err := row.Scan(
		&id.ID, &id.Role, &fp, &id.Status, &id.DisplayName, &id.Description,
		&id.CreatedAt, &id.UpdatedAt, &id.DeactivatedAt, &id.CreatedBy, &id.UpdatedBy, &id.DeactivatedBy,
	); err != nil {
		return identity.Identity{}, err
	}
	if fp != nil {
		id.Fingerprint = *fp
	}
	id.CreatedAt = id.CreatedAt.UTC()
	id.UpdatedAt = id.UpdatedAt.UTC()
	id.DeactivatedAt = utcPtr(id.DeactivatedAt)
	return id, nil
}

func nullableFingerprint(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func isUniqueViolation(err error) bool {
	return isPgCode(err, uniqueViolation)
}

func isForeignKeyViolation(err error) bool {
	return isPgCode(err, foreignKeyViolation)
}

func isPgCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
