package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/middleware"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestRequireAccess_MissingCookie(t *testing.T) {
	t.Parallel()
	w := hit(t, requireAccessEngine(&stubCodec{}), http.MethodGet, "/protected", nil)
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestRequireAccess_InvalidJWT(t *testing.T) {
	t.Parallel()
	w := hit(t, requireAccessEngine(&stubCodec{err: errors.New("bad")}), http.MethodGet, "/protected", []*http.Cookie{
		{Name: "management_access", Value: "not-a-jwt"},
	})
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestRequireAccess_SetsPrincipal(t *testing.T) {
	t.Parallel()
	claims := auth.TokenClaims{
		Use:       auth.TokenUseAccess,
		Subject:   uuid.MustParse("01900000-0000-7000-8000-0000000000aa"),
		Role:      user.RoleAdmin,
		SessionID: uuid.MustParse("01900000-0000-7000-8000-0000000000bb"),
	}
	r := gin.New()
	r.GET("/protected", middleware.RequireAccess(&stubCodec{claims: claims}, "management_access"), func(c *gin.Context) {
		p, ok := middleware.PrincipalFrom(c.Request.Context())
		if !ok {
			c.Status(http.StatusInternalServerError)
			return
		}
		if p.UserID != claims.Subject || p.Role != claims.Role || p.SessionID != claims.SessionID {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Status(http.StatusNoContent)
	})
	w := hit(t, r, http.MethodGet, "/protected", []*http.Cookie{{Name: "management_access", Value: "ok"}})
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestRequireRoles_AdminAllowed(t *testing.T) {
	t.Parallel()
	w := hitRoles(t, user.RoleAdmin)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestRequireRoles_Forbidden(t *testing.T) {
	t.Parallel()
	w := hitRoles(t, user.Role("OPERATOR"))
	if w.Code != http.StatusForbidden || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestRequireRoles_MissingPrincipal(t *testing.T) {
	t.Parallel()
	r := gin.New()
	r.GET("/protected", middleware.RequireRoles(user.RoleAdmin), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	w := hit(t, r, http.MethodGet, "/protected", nil)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d", w.Code)
	}
}

func requireAccessEngine(codec auth.TokenCodec) *gin.Engine {
	r := gin.New()
	r.GET("/protected", middleware.RequireAccess(codec, "management_access"), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	return r
}

func hitRoles(t *testing.T, role user.Role) *httptest.ResponseRecorder {
	t.Helper()
	r := gin.New()
	r.GET("/protected", func(c *gin.Context) {
		c.Request = c.Request.WithContext(middleware.WithPrincipal(c.Request.Context(), middleware.Principal{
			UserID: uuid.MustParse("01900000-0000-7000-8000-0000000000aa"),
			Role:   role,
		}))
		c.Next()
	}, middleware.RequireRoles(user.RoleAdmin, user.RoleSuperadmin), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	return hit(t, r, http.MethodGet, "/protected", nil)
}

func hit(t *testing.T, r *gin.Engine, method, path string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

type stubCodec struct {
	claims auth.TokenClaims
	err    error
}

func (s *stubCodec) Sign(auth.TokenClaims) (string, error) { return "token", nil }
func (s *stubCodec) ParseRefresh(string, time.Time) (auth.TokenClaims, error) {
	return auth.TokenClaims{}, errors.New("unused")
}
func (s *stubCodec) ParseAccess(compact string, _ time.Time) (auth.TokenClaims, error) {
	if s.err != nil {
		return auth.TokenClaims{}, s.err
	}
	if compact == "" {
		return auth.TokenClaims{}, errors.New("empty")
	}
	return s.claims, nil
}
