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

// RequireAccess authenticates the access cookie and stores a Principal.
// Authorization headers are ignored.
func RequireAccess(codec auth.TokenCodec, cookieName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		compact, _ := c.Cookie(cookieName)
		if compact == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		claims, err := codec.ParseAccess(compact, time.Now().UTC())
		if err != nil || claims.Subject == uuid.Nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Request = c.Request.WithContext(WithPrincipal(c.Request.Context(), Principal{
			UserID:    claims.Subject,
			Role:      claims.Role,
			SessionID: claims.SessionID,
		}))
		c.Next()
	}
}

// RequireRoles must run after RequireAccess.
func RequireRoles(roles ...user.Role) gin.HandlerFunc {
	allowed := make(map[user.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(c *gin.Context) {
		p, ok := PrincipalFrom(c.Request.Context())
		if !ok {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		if _, ok := allowed[p.Role]; !ok {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}
}
