package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	domuser "mavlink-device-management-service/internal/domain/user"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
)

// UserRepository is the PostgreSQL domuser.Repository.
type UserRepository struct {
	pool *pg.Pool
}

// NewUserRepository uses the single existing pool.
func NewUserRepository(pool *pg.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// Insert writes one domuser. A duplicate username is a domain conflict.
func (r *UserRepository) Insert(ctx context.Context, u domuser.User) error {
	_, err := r.pool.Exec(ctx, sqlUserInsert,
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
		u.LastActivityAt,
		u.LastLogin,
		u.LastLogout,
		u.Online,
	)
	if pg.IsUniqueViolation(err) {
		return domain.ErrUsernameConflict
	}
	return err
}

// TouchLastActivity updates only last_activity_at for socket presence durability.
func (r *UserRepository) TouchLastActivity(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.execByID(ctx, sqlUserTouchLastActivity, id, at.UTC())
}

// TouchLastLogout updates only last_logout after a successful session revoke.
func (r *UserRepository) TouchLastLogout(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.execByID(ctx, sqlUserTouchLastLogout, id, at.UTC())
}

// SetPresence mirrors a Redis 0↔1 socket transition into Postgres (online + last_activity_at).
func (r *UserRepository) SetPresence(ctx context.Context, id uuid.UUID, online bool, at time.Time) error {
	return r.execByID(ctx, sqlUserSetPresence, id, online, at.UTC())
}

// Update stores status, login-lock, and last_login fields. The trigger refreshes updated_at.
func (r *UserRepository) Update(ctx context.Context, u domuser.User) error {
	return r.execByID(ctx, sqlUserUpdate,
		u.ID,
		u.PasswordHash,
		u.Fullname,
		string(u.Role),
		string(u.Status),
		u.UpdatedBy,
		u.FailedAttempts,
		u.LockedUntil,
		u.LastLogin,
	)
}

func (r *UserRepository) execByID(ctx context.Context, sql string, id uuid.UUID, args ...any) error {
	tag, err := r.pool.Exec(ctx, sql, append([]any{id}, args...)...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

// GetByID returns one row or ErrUserNotFound.
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (domuser.User, error) {
	return r.scanUser(r.pool.QueryRow(ctx, sqlUserGet, id))
}

// GetByIDForUpdate locks the user row inside the caller's transaction.
func (r *UserRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (domuser.User, error) {
	return r.scanUser(r.pool.QueryRow(ctx, sqlUserGetForUpdate, id))
}

// GetByUsername looks up the stored (normalized) username.
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (domuser.User, error) {
	return r.scanUser(r.pool.QueryRow(ctx, sqlUserGetByUsername, username))
}

// List returns a page ordered by created_at descending, then id descending and the total matching row count.
func (r *UserRepository) List(ctx context.Context, filter domuser.ListFilter) ([]domuser.User, int, error) {
	where, filterArgs := userListWhere(filter)
	count, err := pg.QueryCount(ctx, r.pool, "SELECT COUNT(*) FROM users"+where, filterArgs...)
	if err != nil {
		return nil, 0, err
	}
	q, args := userListQuery(filter)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domuser.User, error) {
		return scanUserRow(row)
	})
	return items, count, err
}

func userListWhere(filter domuser.ListFilter) (string, []any) {
	var b strings.Builder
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
		and(`username LIKE $%d ESCAPE '\'`, pg.LikeContains(filter.Username))
	}
	if filter.Fullname != "" {
		and(`fullname LIKE $%d ESCAPE '\'`, pg.LikeContains(filter.Fullname))
	}
	if filter.Online != nil {
		and("online = $%d", *filter.Online)
	}
	return b.String(), args
}

func userListQuery(filter domuser.ListFilter) (string, []any) {
	where, filterArgs := userListWhere(filter)
	n := len(filterArgs)
	q := sqlUserList + where + fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", n+1, n+2)
	args := append(append([]any{}, filterArgs...), filter.Limit, filter.Offset)
	return q, args
}

func (r *UserRepository) scanUser(row pg.RowScanner) (domuser.User, error) {
	u, err := scanUserRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domuser.User{}, domain.ErrUserNotFound
	}
	return u, err
}

func scanUserRow(row pg.RowScanner) (domuser.User, error) {
	var u domuser.User
	if err := row.Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.Fullname, &u.Role, &u.Status,
		&u.CreatedAt, &u.UpdatedAt, &u.CreatedBy, &u.UpdatedBy, &u.FailedAttempts, &u.LockedUntil,
		&u.LastActivityAt, &u.LastLogin, &u.LastLogout, &u.Online,
	); err != nil {
		return domuser.User{}, err
	}
	u.CreatedAt = u.CreatedAt.UTC()
	u.UpdatedAt = u.UpdatedAt.UTC()
	u.LockedUntil = pg.UTCPtr(u.LockedUntil)
	u.LastActivityAt = pg.UTCPtr(u.LastActivityAt)
	u.LastLogin = pg.UTCPtr(u.LastLogin)
	u.LastLogout = pg.UTCPtr(u.LastLogout)
	return u, nil
}
