package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/identity"
)

const uniqueViolation = "23505"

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
		id.Fingerprint,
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

// Update stores a deactivate result. It does not insert a new row.
func (r *IdentityRepository) Update(ctx context.Context, id identity.Identity) error {
	tag, err := r.pool.exec(ctx, sqlIdentityUpdate,
		id.ID,
		string(id.Status),
		id.UpdatedAt,
		id.DeactivatedAt,
		id.UpdatedBy,
		id.DeactivatedBy,
	)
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

// List returns a page ordered by created_at then id.
func (r *IdentityRepository) List(ctx context.Context, limit, offset int) ([]identity.Identity, error) {
	rows, err := r.pool.query(ctx, sqlIdentityList, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (identity.Identity, error) {
		return scanIdentity(row)
	})
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanIdentity(row rowScanner) (identity.Identity, error) {
	var id identity.Identity
	if err := row.Scan(
		&id.ID, &id.Role, &id.Fingerprint, &id.Status, &id.DisplayName, &id.Description,
		&id.CreatedAt, &id.UpdatedAt, &id.DeactivatedAt, &id.CreatedBy, &id.UpdatedBy, &id.DeactivatedBy,
	); err != nil {
		return identity.Identity{}, err
	}
	id.CreatedAt = id.CreatedAt.UTC()
	id.UpdatedAt = id.UpdatedAt.UTC()
	id.DeactivatedAt = utcPtr(id.DeactivatedAt)
	return id, nil
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}
