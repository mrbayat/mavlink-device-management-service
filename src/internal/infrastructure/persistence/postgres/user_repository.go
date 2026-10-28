package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/user"
)

// UserRepository is the PostgreSQL user.Repository.
type UserRepository struct {
	pool *Pool
}

// NewUserRepository uses the single existing pool.
func NewUserRepository(pool *Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// Insert writes one user. A duplicate username is a domain conflict.
func (r *UserRepository) Insert(ctx context.Context, u user.User) error {
	_, err := r.pool.exec(ctx, sqlUserInsert,
		u.ID,
		u.Username,
		u.PasswordHash,
		u.Fullname,
		string(u.Role),
		string(u.Status),
		u.CreatedAt.UTC(),
		u.UpdatedAt.UTC(),
		u.CreatedBy,
		u.UpdatedBy,
		u.FailedAttempts,
		u.LockedUntil,
	)
	if isUniqueViolation(err) {
		return domain.ErrUsernameConflict
	}
	return err
}

// Update stores status and login-lock fields. The trigger refreshes updated_at.
func (r *UserRepository) Update(ctx context.Context, u user.User) error {
	tag, err := r.pool.exec(ctx, sqlUserUpdate,
		u.ID,
		u.PasswordHash,
		u.Fullname,
		string(u.Role),
		string(u.Status),
		u.UpdatedBy,
		u.FailedAttempts,
		u.LockedUntil,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

// GetByID returns one row or ErrUserNotFound.
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (user.User, error) {
	return r.scanUser(r.pool.queryRow(ctx, sqlUserGet, id))
}

// GetByIDForUpdate locks the user row inside the caller's transaction.
func (r *UserRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (user.User, error) {
	return r.scanUser(r.pool.queryRow(ctx, sqlUserGetForUpdate, id))
}

// GetByUsername looks up the stored (normalized) username.
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (user.User, error) {
	return r.scanUser(r.pool.queryRow(ctx, sqlUserGetByUsername, username))
}

// List returns a page ordered by created_at descending, then id descending.
func (r *UserRepository) List(ctx context.Context, filter user.ListFilter) ([]user.User, error) {
	q, args := userListQuery(filter)
	rows, err := r.pool.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (user.User, error) {
		return scanUserRow(row)
	})
}

func userListQuery(filter user.ListFilter) (string, []any) {
	var b strings.Builder
	b.WriteString(sqlUserList)
	args := make([]any, 0, 6)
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
	if filter.Username != "" {
		and(`username LIKE $%d ESCAPE '\'`, likeContains(filter.Username))
	}
	if filter.Fullname != "" {
		and(`fullname LIKE $%d ESCAPE '\'`, likeContains(filter.Fullname))
	}
	fmt.Fprintf(&b, " ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", n, n+1)
	args = append(args, filter.Limit, filter.Offset)
	return b.String(), args
}

func (r *UserRepository) scanUser(row rowScanner) (user.User, error) {
	u, err := scanUserRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, domain.ErrUserNotFound
	}
	return u, err
}

func scanUserRow(row rowScanner) (user.User, error) {
	var u user.User
	if err := row.Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.Fullname, &u.Role, &u.Status,
		&u.CreatedAt, &u.UpdatedAt, &u.CreatedBy, &u.UpdatedBy, &u.FailedAttempts, &u.LockedUntil,
	); err != nil {
		return user.User{}, err
	}
	u.CreatedAt = u.CreatedAt.UTC()
	u.UpdatedAt = u.UpdatedAt.UTC()
	u.LockedUntil = utcPtr(u.LockedUntil)
	return u, nil
}
