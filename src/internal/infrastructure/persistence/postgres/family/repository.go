package family

import (
	"context"
	"errors"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
	refreshtokenpg "mavlink-device-management-service/internal/infrastructure/persistence/postgres/refresh_token"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain/refreshtoken"
)

// FamilyRepository is the PostgreSQL refreshtoken.FamilyRepository.
type FamilyRepository struct {
	pool   *pg.Pool
	tokens *refreshtokenpg.RefreshTokenRepository
}

// NewFamilyRepository uses the single existing pool. Token revoke runs first.
func NewFamilyRepository(pool *pg.Pool, tokens *refreshtokenpg.RefreshTokenRepository) *FamilyRepository {
	return &FamilyRepository{pool: pool, tokens: tokens}
}

// Insert writes a new family.
func (r *FamilyRepository) Insert(ctx context.Context, family refreshtoken.TokenFamily) error {
	_, err := r.pool.Exec(ctx, sqlFamilyInsert,
		family.FamilyID,
		family.UserID,
		family.SessionID,
		family.CreatedAt.UTC(),
		family.RevokedAt,
		pg.NullString(family.RevokedReason),
		family.AbuseCount,
	)
	return err
}

// Get reads the family without locking it.
func (r *FamilyRepository) Get(ctx context.Context, familyID uuid.UUID) (refreshtoken.TokenFamily, error) {
	got, err := scanFamily(r.pool.QueryRow(ctx, sqlFamilyGet, familyID))
	if errors.Is(err, pgx.ErrNoRows) {
		return refreshtoken.TokenFamily{}, refreshtoken.ErrFamilyNotFound
	}
	return got, err
}

// IncrementAbuse adds one to the family's abuse counter and returns the new value.
func (r *FamilyRepository) IncrementAbuse(ctx context.Context, familyID uuid.UUID) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx, sqlFamilyIncrementAbuse, familyID).Scan(&n); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, refreshtoken.ErrFamilyNotFound
		}
		return 0, err
	}
	return n, nil
}

// ResetAbuse writes only when the counter is not already zero.
func (r *FamilyRepository) ResetAbuse(ctx context.Context, familyID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, sqlFamilyResetAbuse, familyID)
	return err
}

// ExistsByUserAndSession reports whether this user has a family for the session.
func (r *FamilyRepository) ExistsByUserAndSession(ctx context.Context, userID, sessionID uuid.UUID) (bool, error) {
	var ok bool
	if err := r.pool.QueryRow(ctx, sqlFamilyExistsByUserSession, userID, sessionID).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

// Revoke retires the family. Callers revoke live tokens first.
func (r *FamilyRepository) Revoke(ctx context.Context, familyID uuid.UUID, at time.Time, reason string) error {
	_, err := r.pool.Exec(ctx, sqlFamilyRevoke, familyID, at.UTC(), reason)
	return err
}

// RevokeAllByUserID retires every family of the user with reason logout_all.
func (r *FamilyRepository) RevokeAllByUserID(ctx context.Context, userID uuid.UUID, at time.Time) error {
	return r.revokeListed(ctx, sqlFamilyIDsByUser, at, refreshtoken.RevokeReasonLogoutAll, userID)
}

// RevokeAllForDisabledAccount retires every family with reason account_disabled.
func (r *FamilyRepository) RevokeAllForDisabledAccount(ctx context.Context, userID uuid.UUID, at time.Time) error {
	return r.revokeListed(ctx, sqlFamilyIDsByUser, at, refreshtoken.RevokeReasonAccountDisabled, userID)
}

// RevokeByUserAndSession retires the login with reason logout_session.
func (r *FamilyRepository) RevokeByUserAndSession(ctx context.Context, userID, sessionID uuid.UUID, at time.Time) error {
	return r.revokeListed(ctx, sqlFamilyIDsByUserSession, at, refreshtoken.RevokeReasonLogoutSession, userID, sessionID)
}

func (r *FamilyRepository) revokeListed(ctx context.Context, q string, at time.Time, reason string, args ...any) error {
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (uuid.UUID, error) {
		var id uuid.UUID
		return id, row.Scan(&id)
	})
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := r.tokens.RevokeActiveByFamily(ctx, id, at); err != nil {
			return err
		}
		if err := r.Revoke(ctx, id, at, reason); err != nil {
			return err
		}
	}
	return nil
}

func scanFamily(row pg.RowScanner) (refreshtoken.TokenFamily, error) {
	var f refreshtoken.TokenFamily
	var reason *string
	if err := row.Scan(
		&f.FamilyID, &f.UserID, &f.SessionID, &f.CreatedAt, &f.RevokedAt, &reason, &f.AbuseCount,
	); err != nil {
		return refreshtoken.TokenFamily{}, err
	}
	if reason != nil {
		f.RevokedReason = *reason
	}
	f.CreatedAt = f.CreatedAt.UTC()
	f.RevokedAt = pg.UTCPtr(f.RevokedAt)
	return f, nil
}
