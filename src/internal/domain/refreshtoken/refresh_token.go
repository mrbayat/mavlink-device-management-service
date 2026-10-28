package refreshtoken

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/user"
)

// RefreshToken is one issued refresh JWT's server-side record. The JWT itself
// is not stored; TokenHash is its SHA-256 hex.
type RefreshToken struct {
	TokenHash string
	JTI       uuid.UUID
	UserID    uuid.UUID
	SessionID uuid.UUID
	Role      user.Role
	ExpiresAt time.Time
	CreatedAt time.Time
	RevokedAt *time.Time
	IsActive  bool

	ReplacedByJTI uuid.UUID
	// SuccessorTokenEnc is the successor refresh JWT, encrypted and bound to
	// this row's TokenHash. String redacts it. It must not reach a log, a
	// metric, or a response.
	SuccessorTokenEnc []byte
	SuccessorKeyID    string
	// SupersededAt is when normal rotation replaced this token. A row revoked
	// by logout has RevokedAt set and SupersededAt nil, and rotation cannot
	// recover it.
	SupersededAt *time.Time
	Generation   int
	// FamilyID is the rotation chain. Nil means the chain has no family and
	// therefore cannot trigger reuse detection. The next rotation may adopt one.
	FamilyID *uuid.UUID
}

// NewRefreshTokenInput is the constructor input for a live refresh row.
type NewRefreshTokenInput struct {
	TokenHash string
	JTI       uuid.UUID
	UserID    uuid.UUID
	SessionID uuid.UUID
	Role      user.Role
	ExpiresAt time.Time
	// Now is the creation instant. The zero time is the only place this
	// constructor reads the wall clock.
	Now time.Time
}

// NewRefreshToken builds a live row at generation 0 with no family.
func NewRefreshToken(input NewRefreshTokenInput) *RefreshToken {
	now := input.Now.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return &RefreshToken{
		TokenHash:  input.TokenHash,
		JTI:        input.JTI,
		UserID:     input.UserID,
		SessionID:  input.SessionID,
		Role:       input.Role,
		ExpiresAt:  input.ExpiresAt,
		CreatedAt:  now,
		IsActive:   true,
		Generation: 0,
		FamilyID:   nil,
	}
}

// AsSuccessorOf places a freshly minted token next in previous's chain. The
// generation increases by one and the family is copied. Rotation does not
// start a new family.
func (t *RefreshToken) AsSuccessorOf(previous *RefreshToken) {
	t.Generation = previous.Generation + 1
	if previous.FamilyID == nil {
		t.FamilyID = nil
		return
	}
	id := *previous.FamilyID
	t.FamilyID = &id
}

// JoinFamily attaches the token to a chain. Used when a login is first issued
// and when a chain that has no family yet adopts one.
func (t *RefreshToken) JoinFamily(familyID uuid.UUID) {
	t.FamilyID = &familyID
}

// String redacts SuccessorTokenEnc. The ciphertext is never part of the text.
func (t RefreshToken) String() string {
	successor := "empty"
	if len(t.SuccessorTokenEnc) > 0 {
		successor = "redacted"
	}
	family := ""
	if t.FamilyID != nil {
		family = t.FamilyID.String()
	}
	return fmt.Sprintf(
		"refresh_token jti=%s user_id=%s session_id=%s role=%s generation=%d family_id=%s active=%t successor=%s",
		t.JTI, t.UserID, t.SessionID, t.Role, t.Generation, family, t.IsActive, successor,
	)
}
