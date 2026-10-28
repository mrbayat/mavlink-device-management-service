package refreshtoken

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Lock order, on every write path: the refresh_tokens row is locked first, and
// the family only after that. Reading a family does not take a lock. Locking
// the family on that read deadlocks with revoke, which needs the token rows first.
//
// The next phase keeps this order and does not reorder it:
//  1. SHA-256 hex of the JWT before the transaction.
//  2. Mint the new JWT and encrypt the successor with AAD equal to the old
//     row's hash, both outside the lock.
//  3. Transaction: lock by jti, classify, and on rotated insert the successor
//     at generation+1 and Supersede.
//  4. After commit, write the replay mapping. A Redis failure must not become
//     a 401.
//  5. Grace and legacy grace perform no write. They return the same successor
//     from Redis or by decrypting the column.

// RefreshTokenRepository persists refresh token rows.
type RefreshTokenRepository interface {
	// GetByJTIForUpdate locks the refresh token row inside the caller's
	// transaction and returns ErrRefreshTokenNotFound when the jti is absent.
	// Lock order: this token row first, the family afterward. It does not lock
	// the family.
	GetByJTIForUpdate(ctx context.Context, jti uuid.UUID) (RefreshToken, error)

	// HeadGeneration returns the highest generation stored for the family.
	// Lock order: the caller already holds the presented token row; this read
	// does not lock the family.
	HeadGeneration(ctx context.Context, familyID uuid.UUID) (int, error)

	// Insert writes a new refresh token row.
	// Lock order: during rotation the presented token row is already locked.
	// This insert does not lock the family.
	Insert(ctx context.Context, token RefreshToken) error

	// Supersede records a normal rotation of the row identified by oldTokenHash:
	// is_active false, revoked_at and superseded_at both set to the rotation
	// instant, replaced_by_jti, successor_token_enc, and successor_key_id.
	// Lock order: the token row is already locked. This method does not lock
	// the family.
	Supersede(ctx context.Context, oldTokenHash string, at time.Time, replacedByJTI uuid.UUID, successorTokenEnc []byte, successorKeyID string) error

	// RevokeActiveByFamily retires live tokens in the family: is_active false
	// and revoked_at set to at. superseded_at is left untouched, so the row
	// cannot be recovered by rotation.
	// Lock order: these token rows first, the family afterward. This method
	// does not lock the family.
	RevokeActiveByFamily(ctx context.Context, familyID uuid.UUID, at time.Time) error
}

// FamilyRepository persists rotation chains. A family is revoked, never
// hard-deleted.
type FamilyRepository interface {
	// Insert writes a new family. Tokens that point at it are inserted only
	// after this row exists.
	// Lock order: no token row is locked by this insert. A later token lock
	// still comes before any family lock.
	Insert(ctx context.Context, family TokenFamily) error

	// Get reads the family and returns ErrFamilyNotFound when it is absent.
	// It does not lock the row.
	// Lock order: when called after the token lock, this read must stay
	// unlocked. Locking the family here deadlocks with revoke.
	Get(ctx context.Context, familyID uuid.UUID) (TokenFamily, error)

	// IncrementAbuse adds one to the family's abuse counter and returns the
	// value after the write.
	// Lock order: the presented token row is already locked; this is the later
	// family write.
	IncrementAbuse(ctx context.Context, familyID uuid.UUID) (int, error)

	// ResetAbuse sets the counter back to zero. It writes only when the counter
	// is not already zero.
	// Lock order: the presented token row is already locked; this family write
	// comes after that lock.
	ResetAbuse(ctx context.Context, familyID uuid.UUID) error

	// ExistsByUserAndSession reports whether this user has a family for the
	// session, including one that is already revoked. It does not lock the row.
	// A missing row means the session was never this user's. A present revoked
	// row means logout already happened and can be repeated.
	ExistsByUserAndSession(ctx context.Context, userID, sessionID uuid.UUID) (bool, error)

	// Revoke retires the family at the given instant with reason. Live tokens
	// are revoked first, through RevokeActiveByFamily, so this write does not
	// run while those token locks are still to be taken.
	// Lock order: token rows first, then this family row.
	Revoke(ctx context.Context, familyID uuid.UUID, at time.Time, reason string) error

	// RevokeAllByUserID retires every family of the user with reason logout_all.
	// Lock order: for each family, its live token rows first, then the family.
	RevokeAllByUserID(ctx context.Context, userID uuid.UUID, at time.Time) error

	// RevokeAllForDisabledAccount retires every family of the user with reason
	// account_disabled. Change and set password keep RevokeAllByUserID.
	// Lock order: for each family, its live token rows first, then the family.
	RevokeAllForDisabledAccount(ctx context.Context, userID uuid.UUID, at time.Time) error

	// RevokeByUserAndSession retires the login identified by user and session
	// with reason logout_session.
	// Lock order: that family's live token rows first, then the family row.
	RevokeByUserAndSession(ctx context.Context, userID, sessionID uuid.UUID, at time.Time) error
}
