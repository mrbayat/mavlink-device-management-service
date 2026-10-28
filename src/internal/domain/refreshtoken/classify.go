package refreshtoken

import (
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/user"
)

// Outcome is what should happen to a presented refresh token.
type Outcome int

const (
	// OutcomeRotated: the token is live and should be rotated.
	OutcomeRotated Outcome = iota
	// OutcomeGrace: the token was superseded recently enough that the successor
	// it already produced should be served again. No new rotation occurs.
	OutcomeGrace
	// OutcomeLegacyGrace: revoked_at is set and superseded_at is empty. The
	// domain cannot tell logout from a rotation that predates the column. The
	// next phase resolves it against the replay cache. This outcome requests
	// no write.
	OutcomeLegacyGrace
	// OutcomeStale: superseded too long ago to still serve the successor. On
	// its own this is not theft.
	OutcomeStale
)

func (o Outcome) String() string {
	switch o {
	case OutcomeRotated:
		return "rotated"
	case OutcomeGrace:
		return "grace"
	case OutcomeLegacyGrace:
		return "legacy_grace"
	case OutcomeStale:
		return "stale"
	default:
		return "unknown"
	}
}

// ClassifyInput is everything the pure classifier needs. Now is supplied so
// every decision in one request shares a single instant.
type ClassifyInput struct {
	Row           *RefreshToken
	PresentedHash string
	Now           time.Time
	GraceWindow   time.Duration

	// Family is the chain Row belongs to, or nil when the row has no family.
	// It is also treated as nil whenever PolicyFamily is false.
	Family *TokenFamily
	// HeadGeneration is the highest generation the family has reached.
	HeadGeneration int
	FamilyMaxAge   time.Duration
	AbuseThreshold int
	// PolicyFamily enables every family-derived judgement. With it false the
	// function behaves as it did before families existed, which makes theft
	// detection impossible. That is done by discarding the family pointer, not
	// by a flag check inside each rule.
	PolicyFamily bool

	// ClaimSessionID is the session id from the presented refresh JWT. It is
	// compared with Row.SessionID only when both are non-empty.
	ClaimSessionID uuid.UUID
	// ClaimRole, when non-empty, must match Row.Role.
	ClaimRole user.Role
	// SessionBinding selects how a session mismatch is treated.
	SessionBinding SessionBindingMode
}

// Decision is the classifier result. Grace and legacy grace request no write:
// BumpAbuse and RevokeFamily stay false. When Err is set it is authoritative,
// except reuse detection, which also sets OutcomeStale.
type Decision struct {
	Outcome Outcome
	Err     error

	BumpAbuse    bool
	RevokeFamily bool
	RevokeReason string

	// SessionMismatch is set when the presented JWT names a different session
	// than the stored row. Log mode continues classification; enforce mode
	// also sets Err.
	SessionMismatch bool
}

// ClassifyPresentedToken decides the fate of a presented refresh token from the
// locked row and its family alone. It performs no I/O and reads no clock.
//
// Rule order is load-bearing and stays inside this one function.
func ClassifyPresentedToken(in ClassifyInput) Decision {
	d := classifyPresentedToken(in)
	if in.SessionBinding == SessionBindingLog && sessionMismatch(in) {
		d.SessionMismatch = true
	}
	return d
}

func classifyPresentedToken(in ClassifyInput) Decision {
	row := in.Row
	if row == nil {
		return Decision{Err: ErrRefreshTokenNotFound}
	}

	// The jti matched a row but the token body did not, so the presenter holds
	// a different token than the one this row records.
	if row.TokenHash != in.PresentedHash {
		return Decision{Err: ErrRefreshTokenInvalid}
	}

	// Role is checked only when the claim is present. An empty claim is a token
	// from before this check.
	if in.ClaimRole != "" && in.ClaimRole != row.Role {
		d := Decision{Err: ErrRefreshTokenClientMismatch}
		if in.PolicyFamily && row.FamilyID != nil {
			d.RevokeFamily = true
			d.RevokeReason = RevokeReasonRoleMismatch
		}
		return d
	}

	// Session binding. Either side empty must not fail the request. Enforce
	// rejects; log only marks the decision and falls through.
	if in.SessionBinding == SessionBindingEnforce && sessionMismatch(in) {
		d := Decision{Err: ErrRefreshTokenClientMismatch, SessionMismatch: true}
		if in.PolicyFamily && row.FamilyID != nil {
			d.RevokeFamily = true
			d.RevokeReason = RevokeReasonSessionMismatch
		}
		return d
	}

	// Expiry of the token itself outranks anything about its chain.
	if !row.ExpiresAt.After(in.Now) {
		return Decision{Err: ErrRefreshTokenExpired}
	}

	// Discarding the pointer, rather than checking the flag at each rule below,
	// is what makes "policy off" identical to the pre-family behaviour.
	family := in.Family
	if !in.PolicyFamily {
		family = nil
	}

	if family.IsRevoked() {
		return Decision{Err: ErrRefreshTokenFamilyRevoked}
	}

	// Reported as expiry so a distinct code does not reveal that families exist.
	if family != nil && in.Now.Sub(family.CreatedAt) > in.FamilyMaxAge {
		return Decision{Err: ErrRefreshTokenExpired}
	}

	if row.IsActive && row.RevokedAt == nil {
		return Decision{Outcome: OutcomeRotated}
	}

	// Revoked without a supersede stamp. Postgres cannot tell logout from a
	// rotation that predates the column. No write is requested.
	if row.SupersededAt == nil {
		return Decision{Outcome: OutcomeLegacyGrace}
	}

	// Inclusive edge: a presentation exactly at the window boundary is still
	// inside the promise made to the client. No write is requested.
	if in.Now.Sub(*row.SupersededAt) <= in.GraceWindow {
		return Decision{Outcome: OutcomeGrace}
	}

	// No family to reason about. A late presentation is just late, and theft
	// detection stays off. This also covers PolicyFamily false.
	if family == nil {
		return Decision{Outcome: OutcomeStale}
	}

	// A gap of one is the ordinary shape of a lost response. A gap of two or
	// more means two holders of the chain.
	if in.HeadGeneration-row.Generation >= 2 {
		return Decision{
			Outcome:      OutcomeStale,
			Err:          ErrRefreshTokenReuseDetected,
			RevokeFamily: true,
			RevokeReason: RevokeReasonHeadGap,
		}
	}

	d := Decision{Outcome: OutcomeStale, BumpAbuse: true}
	if family.AbuseCount+1 >= in.AbuseThreshold {
		d.Err = ErrRefreshTokenReuseDetected
		d.RevokeFamily = true
		d.RevokeReason = RevokeReasonAbuseThreshold
	}
	return d
}
