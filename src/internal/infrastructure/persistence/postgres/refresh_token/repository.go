package refreshtoken

import (
	"context"
	"errors"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	domrefreshtoken "mavlink-device-management-service/internal/domain/refreshtoken"
)

// RefreshTokenRepository is the PostgreSQL domrefreshtoken.RefreshTokenRepository.
type RefreshTokenRepository struct {
	pool *pg.Pool
}

// NewRefreshTokenRepository uses the single existing pool.
func NewRefreshTokenRepository(pool *pg.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool: pool}
}

// GetByJTIForUpdate locks the refresh token row. It does not lock the family.
func (r *RefreshTokenRepository) GetByJTIForUpdate(ctx context.Context, jti uuid.UUID) (domrefreshtoken.RefreshToken, error) {
	got, err := scanRefreshToken(r.pool.QueryRow(ctx, sqlRefreshGetByJTIForUpdate, jti))
	if errors.Is(err, pgx.ErrNoRows) {
		return domrefreshtoken.RefreshToken{}, domrefreshtoken.ErrRefreshTokenNotFound
	}
	return got, err
}

// HeadGeneration returns the highest generation stored for the family.
func (r *RefreshTokenRepository) HeadGeneration(ctx context.Context, familyID uuid.UUID) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx, sqlRefreshHeadGeneration, familyID).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// Insert writes a new refresh token row.
func (r *RefreshTokenRepository) Insert(ctx context.Context, token domrefreshtoken.RefreshToken) error {
	var replaced any
	if token.ReplacedByJTI != uuid.Nil {
		replaced = token.ReplacedByJTI
	}
	_, err := r.pool.Exec(ctx, sqlRefreshInsert,
		token.TokenHash,
		token.JTI,
		token.UserID,
		token.SessionID,
		string(token.Role),
		token.ExpiresAt.UTC(),
		token.CreatedAt.UTC(),
		token.RevokedAt,
		token.IsActive,
		replaced,
		token.SuccessorTokenEnc,
		pg.NullString(token.SuccessorKeyID),
		token.SupersededAt,
		token.Generation,
		token.FamilyID,
	)
	return err
}

// Supersede records a normal rotation of the row identified by oldTokenHash.
func (r *RefreshTokenRepository) Supersede(ctx context.Context, oldTokenHash string, at time.Time, replacedByJTI uuid.UUID, successorTokenEnc []byte, successorKeyID string) error {
	_, err := r.pool.Exec(ctx, sqlRefreshSupersede, oldTokenHash, at.UTC(), replacedByJTI, successorTokenEnc, successorKeyID)
	return err
}

// RevokeActiveByFamily retires live tokens. superseded_at is left untouched.
func (r *RefreshTokenRepository) RevokeActiveByFamily(ctx context.Context, familyID uuid.UUID, at time.Time) error {
	_, err := r.pool.Exec(ctx, sqlRefreshRevokeActiveByFamily, familyID, at.UTC())
	return err
}

func scanRefreshToken(row pg.RowScanner) (domrefreshtoken.RefreshToken, error) {
	var t domrefreshtoken.RefreshToken
	var replaced *uuid.UUID
	var keyID *string
	if err := row.Scan(
		&t.TokenHash, &t.JTI, &t.UserID, &t.SessionID, &t.Role, &t.ExpiresAt, &t.CreatedAt,
		&t.RevokedAt, &t.IsActive, &replaced, &t.SuccessorTokenEnc, &keyID,
		&t.SupersededAt, &t.Generation, &t.FamilyID,
	); err != nil {
		return domrefreshtoken.RefreshToken{}, err
	}
	if replaced != nil {
		t.ReplacedByJTI = *replaced
	}
	if keyID != nil {
		t.SuccessorKeyID = *keyID
	}
	t.ExpiresAt = t.ExpiresAt.UTC()
	t.CreatedAt = t.CreatedAt.UTC()
	t.RevokedAt = pg.UTCPtr(t.RevokedAt)
	t.SupersededAt = pg.UTCPtr(t.SupersededAt)
	return t, nil
}
