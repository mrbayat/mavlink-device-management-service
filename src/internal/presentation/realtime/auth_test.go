package realtime_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/realtime"
)

func TestAuthenticateRequest_MissingCookie(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/", nil)
	_, err := realtime.AuthenticateRequest(req, &stubCodec{}, "management_access", time.Now().UTC(), user.RoleAdmin, user.RoleSuperadmin)
	if !errors.Is(err, middleware.ErrAccessRequired) {
		t.Fatalf("got %v", err)
	}
}

func TestAuthenticateRequest_InvalidCookie(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/", nil)
	req.AddCookie(&http.Cookie{Name: "management_access", Value: "bad"})
	_, err := realtime.AuthenticateRequest(req, &stubCodec{err: errors.New("bad jwt")}, "management_access", time.Now().UTC(), user.RoleAdmin)
	if !errors.Is(err, middleware.ErrAccessRequired) {
		t.Fatalf("got %v", err)
	}
}

func TestAuthenticateRequest_ForbiddenRole(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/", nil)
	req.AddCookie(&http.Cookie{Name: "management_access", Value: "ok"})
	_, err := realtime.AuthenticateRequest(
		req,
		&stubCodec{claims: auth.TokenClaims{
			Subject: uuid.MustParse("01900000-0000-7000-8000-0000000000aa"),
			Role:    user.Role("OPERATOR"),
		}},
		"management_access",
		time.Now().UTC(),
		user.RoleAdmin,
		user.RoleSuperadmin,
	)
	if !errors.Is(err, middleware.ErrForbidden) {
		t.Fatalf("got %v", err)
	}
}

func TestAuthenticateRequest_AdminOK(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/", nil)
	req.AddCookie(&http.Cookie{Name: "management_access", Value: "ok"})
	wantID := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	p, err := realtime.AuthenticateRequest(
		req,
		&stubCodec{claims: auth.TokenClaims{
			Subject: wantID,
			Role:    user.RoleAdmin,
		}},
		"management_access",
		time.Now().UTC(),
		user.RoleAdmin,
		user.RoleSuperadmin,
	)
	if err != nil {
		t.Fatal(err)
	}
	if p.UserID != wantID || p.Role != user.RoleAdmin {
		t.Fatalf("principal=%+v", p)
	}
}

func TestAuthenticateRequest_SuperadminOK(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/", nil)
	req.AddCookie(&http.Cookie{Name: "management_access", Value: "ok"})
	_, err := realtime.AuthenticateRequest(
		req,
		&stubCodec{claims: auth.TokenClaims{
			Subject: uuid.MustParse("01900000-0000-7000-8000-0000000000bb"),
			Role:    user.RoleSuperadmin,
		}},
		"management_access",
		time.Now().UTC(),
		user.RoleAdmin,
		user.RoleSuperadmin,
	)
	if err != nil {
		t.Fatal(err)
	}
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
