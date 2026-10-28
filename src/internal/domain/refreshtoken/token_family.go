package refreshtoken

import (
	"time"

	"github.com/google/uuid"
)

// Reasons a family stops being usable. They are stored on the row and reported
// as a metric label, so the vocabulary is fixed.
const (
	// RevokeReasonHeadGap: a token was presented far enough behind the chain
	// head that two holders must exist.
	RevokeReasonHeadGap = "head_gap"
	// RevokeReasonAbuseThreshold: too many stale presentations accumulated on
	// one family, none damning alone.
	RevokeReasonAbuseThreshold = "abuse_threshold"
	// RevokeReasonLogoutAll: the user logged out of every session.
	RevokeReasonLogoutAll = "logout_all"
	// RevokeReasonLogoutSession: one session was logged out.
	RevokeReasonLogoutSession = "logout_session"
	// RevokeReasonSessionMismatch: the presented token named a different session
	// than the row it unlocked. Written only when session binding is enforce
	// and the family policy is on.
	RevokeReasonSessionMismatch = "session_mismatch"
	// RevokeReasonAccountDisabled: the account was disabled, so every live
	// session of that user stops. Distinct from logout_all, which is a password
	// change or an explicit logout of every session.
	RevokeReasonAccountDisabled = "account_disabled"
	// RevokeReasonRoleMismatch: the presented role claim does not match the row.
	RevokeReasonRoleMismatch = "role_mismatch"
)

// TokenFamily is one login's rotation chain. Every refresh token issued from
// that login carries its family id, which is what lets a presented token be
// judged against the chain rather than in isolation.
//
// AbuseCount is how many stale presentations in a row were a single generation
// behind the head. A successful rotation clears it. That clearing is not
// implemented in this phase; the field and its meaning live on the entity.
type TokenFamily struct {
	FamilyID  uuid.UUID
	UserID    uuid.UUID
	SessionID uuid.UUID
	CreatedAt time.Time
	// RevokedAt, once set, denies every token in the family regardless of that
	// token's own state. Families are revoked, not hard-deleted.
	RevokedAt     *time.Time
	RevokedReason string
	AbuseCount    int
}

// IsRevoked reports whether the family has been retired. A nil receiver is not
// revoked, which is how a missing family stays outside theft detection.
func (f *TokenFamily) IsRevoked() bool {
	return f != nil && f.RevokedAt != nil
}
