package middleware

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/user"
)

var (
	// ErrAccessRequired is a missing or unusable access cookie.
	ErrAccessRequired = errors.New("access required")
	// ErrForbidden is a valid access token whose role is not allowed.
	ErrForbidden = errors.New("forbidden")
)

// AuthenticateAccessCookie parses the access cookie into a Principal.
// Authorization headers are ignored. Missing/invalid cookies return ErrAccessRequired.
func AuthenticateAccessCookie(r *http.Request, codec auth.TokenCodec, cookieName string, now time.Time) (Principal, error) {
	if r == nil || codec == nil {
		return Principal{}, ErrAccessRequired
	}
	cookie, err := r.Cookie(cookieName)
	if err != nil || cookie == nil || cookie.Value == "" {
		return Principal{}, ErrAccessRequired
	}
	claims, err := codec.ParseAccess(cookie.Value, now.UTC())
	if err != nil || claims.Subject == uuid.Nil {
		return Principal{}, ErrAccessRequired
	}
	return Principal{
		UserID:    claims.Subject,
		Role:      claims.Role,
		SessionID: claims.SessionID,
	}, nil
}

// AuthorizeRoles returns ErrForbidden when p.Role is not in roles.
func AuthorizeRoles(p Principal, roles ...user.Role) error {
	for _, role := range roles {
		if p.Role == role {
			return nil
		}
	}
	return ErrForbidden
}

// RequireAccess authenticates the access cookie and stores a Principal.
// Authorization headers are ignored.
func RequireAccess(codec auth.TokenCodec, cookieName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, err := AuthenticateAccessCookie(c.Request, codec, cookieName, time.Now().UTC())
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Request = c.Request.WithContext(WithPrincipal(c.Request.Context(), p))
		c.Next()
	}
}

// RequireRoles must run after RequireAccess.
func RequireRoles(roles ...user.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := PrincipalFrom(c.Request.Context())
		if !ok {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		if err := AuthorizeRoles(p, roles...); err != nil {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}
}
