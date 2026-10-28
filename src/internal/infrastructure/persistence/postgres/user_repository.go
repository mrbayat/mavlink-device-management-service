package postgres

import (
	"context"
	"errors"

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

func (r *UserRepository) scanUser(row rowScanner) (user.User, error) {
	var u user.User
	err := row.Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.Fullname, &u.Role, &u.Status,
		&u.CreatedAt, &u.UpdatedAt, &u.CreatedBy, &u.UpdatedBy, &u.FailedAttempts, &u.LockedUntil,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return user.User{}, err
	}
	u.CreatedAt = u.CreatedAt.UTC()
	u.UpdatedAt = u.UpdatedAt.UTC()
	u.LockedUntil = utcPtr(u.LockedUntil)
	return u, nil
}
