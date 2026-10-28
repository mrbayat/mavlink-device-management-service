package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain/refreshtoken"
)

// RefreshTokenRepository is the PostgreSQL refreshtoken.RefreshTokenRepository.
type RefreshTokenRepository struct {
	pool *Pool
}

// NewRefreshTokenRepository uses the single existing pool.
func NewRefreshTokenRepository(pool *Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool: pool}
}

// GetByJTIForUpdate locks the refresh token row. It does not lock the family.
func (r *RefreshTokenRepository) GetByJTIForUpdate(ctx context.Context, jti uuid.UUID) (refreshtoken.RefreshToken, error) {
	got, err := scanRefreshToken(r.pool.queryRow(ctx, sqlRefreshGetByJTIForUpdate, jti))
	if errors.Is(err, pgx.ErrNoRows) {
		return refreshtoken.RefreshToken{}, refreshtoken.ErrRefreshTokenNotFound
	}
	return got, err
}

// HeadGeneration returns the highest generation stored for the family.
func (r *RefreshTokenRepository) HeadGeneration(ctx context.Context, familyID uuid.UUID) (int, error) {
	var n int
	if err := r.pool.queryRow(ctx, sqlRefreshHeadGeneration, familyID).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// Insert writes a new refresh token row.
func (r *RefreshTokenRepository) Insert(ctx context.Context, token refreshtoken.RefreshToken) error {
	var replaced any
	if token.ReplacedByJTI != uuid.Nil {
		replaced = token.ReplacedByJTI
	}
	_, err := r.pool.exec(ctx, sqlRefreshInsert,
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
		nullString(token.SuccessorKeyID),
		token.SupersededAt,
		token.Generation,
		token.FamilyID,
	)
	return err
}

// Supersede records a normal rotation of the row identified by oldTokenHash.
func (r *RefreshTokenRepository) Supersede(ctx context.Context, oldTokenHash string, at time.Time, replacedByJTI uuid.UUID, successorTokenEnc []byte, successorKeyID string) error {
	_, err := r.pool.exec(ctx, sqlRefreshSupersede, oldTokenHash, at.UTC(), replacedByJTI, successorTokenEnc, successorKeyID)
	return err
}

// RevokeActiveByFamily retires live tokens. superseded_at is left untouched.
func (r *RefreshTokenRepository) RevokeActiveByFamily(ctx context.Context, familyID uuid.UUID, at time.Time) error {
	_, err := r.pool.exec(ctx, sqlRefreshRevokeActiveByFamily, familyID, at.UTC())
	return err
}

func scanRefreshToken(row rowScanner) (refreshtoken.RefreshToken, error) {
	var t refreshtoken.RefreshToken
	var replaced *uuid.UUID
	var keyID *string
	if err := row.Scan(
		&t.TokenHash, &t.JTI, &t.UserID, &t.SessionID, &t.Role, &t.ExpiresAt, &t.CreatedAt,
		&t.RevokedAt, &t.IsActive, &replaced, &t.SuccessorTokenEnc, &keyID,
		&t.SupersededAt, &t.Generation, &t.FamilyID,
	); err != nil {
		return refreshtoken.RefreshToken{}, err
	}
	if replaced != nil {
		t.ReplacedByJTI = *replaced
	}
	if keyID != nil {
		t.SuccessorKeyID = *keyID
	}
	t.ExpiresAt = t.ExpiresAt.UTC()
	t.CreatedAt = t.CreatedAt.UTC()
	t.RevokedAt = utcPtr(t.RevokedAt)
	t.SupersededAt = utcPtr(t.SupersededAt)
	return t, nil
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
