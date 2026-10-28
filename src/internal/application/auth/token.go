package auth

import (
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/user"
)

const (
	TokenUseAccess  = "access"
	TokenUseRefresh = "refresh"
)

// TokenClaims is the identity of one management token. The signer adds iss,
// aud, and the fixed ES256 header.
type TokenClaims struct {
	Use       string
	Subject   uuid.UUID
	Role      user.Role
	SessionID uuid.UUID
	JTI       uuid.UUID
	IssuedAt  time.Time
	ExpiresAt time.Time
}

// TokenSigner produces a compact JWT. Implementations must not log the token.
type TokenSigner interface {
	Sign(claims TokenClaims) (string, error)
}

// TokenCodec signs and parses management tokens. ParseRefresh requires
// use=refresh; ParseAccess requires use=access.
type TokenCodec interface {
	TokenSigner
	ParseRefresh(compact string, now time.Time) (TokenClaims, error)
	ParseAccess(compact string, now time.Time) (TokenClaims, error)
}

// PasswordHasher hashes and compares passwords. The domain does not hash.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) (bool, error)
}
