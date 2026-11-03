package middleware

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/user"
)

// ErrPrincipalMissing means a protected handler ran without RequireAccess.
var ErrPrincipalMissing = errors.New("request principal is missing")

type principalKey struct{}

// Principal is the authenticated operator extracted from the access JWT.
// The raw token is never stored here.
type Principal struct {
	UserID    uuid.UUID
	Role      user.Role
	SessionID uuid.UUID
}

// WithPrincipal stores p on ctx. It does not store the JWT.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom returns the authenticated operator if RequireAccess already ran.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	if !ok || p.UserID == uuid.Nil {
		return Principal{}, false
	}
	return p, true
}

// RequirePrincipal returns the principal or ErrPrincipalMissing.
func RequirePrincipal(ctx context.Context) (Principal, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return Principal{}, ErrPrincipalMissing
	}
	return p, nil
}
