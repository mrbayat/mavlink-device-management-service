package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appauth "mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestLogin_SetsCookiesWithoutRawTokens(t *testing.T) {
	gin.SetMode(gin.TestMode)
	account := user.User{
		ID:           user.SuperadminID,
		Username:     "superadmin",
		PasswordHash: "stored",
		Role:         user.RoleSuperadmin,
		Status:       user.StatusActive,
	}
	users := &authUsers{row: account}
	svc := mustLoginService(t, users, &authHasher{password: "secret", stored: "stored"}, &authSigner{})
	h := NewAuth(svc, response.New(), config.AuthCookieConfig{
		AccessName:  "management_access",
		RefreshName: "management_refresh",
		AccessPath:  "/",
		RefreshPath: "/api/management/v1/auth/refresh",
		HTTPOnly:    true,
		SameSite:    "strict",
	})
	r := gin.New()
	r.POST("/api/management/v1/auth/login", h.Login)

	req := httptest.NewRequest(http.MethodPost, "/api/management/v1/auth/login", strings.NewReader(`{"username":"superadmin","password":"secret"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("cookies = %+v", cookies)
	}
	byName := map[string]*http.Cookie{}
	for _, c := range cookies {
		byName[c.Name] = c
	}
	access := byName["management_access"]
	refresh := byName["management_refresh"]
	if access == nil || refresh == nil {
		t.Fatalf("cookies = %+v", cookies)
	}
	if !access.HttpOnly || !refresh.HttpOnly {
		t.Fatal("cookies must be HttpOnly")
	}
	if access.Path != "/" || refresh.Path != "/api/management/v1/auth/refresh" {
		t.Fatalf("paths access=%q refresh=%q", access.Path, refresh.Path)
	}
	if access.Value == "" || refresh.Value == "" {
		t.Fatal("cookie values are empty")
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["access_token"]; ok {
		t.Fatal("body contains access_token")
	}
	if _, ok := body["refresh_token"]; ok {
		t.Fatal("body contains refresh_token")
	}
	if body["role"] != "SUPERADMIN" {
		t.Fatalf("body = %v", body)
	}
	if strings.Contains(w.Body.String(), "access.") {
		t.Fatal("raw token leaked into body")
	}
}

func TestLogin_UnauthorizedOnBadCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	users := &authUsers{}
	svc := mustLoginService(t, users, &authHasher{password: "secret", stored: "stored"}, &authSigner{})
	h := NewAuth(svc, response.New(), config.AuthCookieConfig{
		AccessName: "management_access", RefreshName: "management_refresh",
		AccessPath: "/", RefreshPath: "/refresh", HTTPOnly: true, SameSite: "strict",
	})
	r := gin.New()
	r.POST("/login", h.Login)
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"username":"nope","password":"secret"}`))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", w.Code)
	}
	if w.Body.Len() != 0 {
		t.Fatalf("body = %q", w.Body.String())
	}
}

func mustLoginService(t *testing.T, users *authUsers, hasher *authHasher, signer *authSigner) *appauth.Service {
	t.Helper()
	svc, err := appauth.NewService(users, &authTokens{}, &authFamilies{}, authTx{}, hasher, signer, appauth.Policy{
		MaxPasswordLength: 128,
		FailureThreshold:  5,
		LockDuration:      time.Minute,
		AccessTTL:         time.Minute,
		RefreshTTL:        time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

type authTx struct{}

func (authTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (authTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type authUsers struct{ row user.User }

func (f *authUsers) Insert(context.Context, user.User) error { return nil }
func (f *authUsers) GetByID(context.Context, uuid.UUID) (user.User, error) {
	if f.row.ID == uuid.Nil {
		return user.User{}, domain.ErrUserNotFound
	}
	return f.row, nil
}
func (f *authUsers) GetByUsername(_ context.Context, username string) (user.User, error) {
	if f.row.Username != username {
		return user.User{}, domain.ErrUserNotFound
	}
	return f.row, nil
}
func (f *authUsers) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (user.User, error) {
	return f.GetByID(ctx, id)
}
func (f *authUsers) Update(_ context.Context, u user.User) error { f.row = u; return nil }

type authTokens struct{}

func (authTokens) GetByJTIForUpdate(context.Context, uuid.UUID) (refreshtoken.RefreshToken, error) {
	return refreshtoken.RefreshToken{}, refreshtoken.ErrRefreshTokenNotFound
}
func (authTokens) HeadGeneration(context.Context, uuid.UUID) (int, error)  { return 0, nil }
func (authTokens) Insert(context.Context, refreshtoken.RefreshToken) error { return nil }
func (authTokens) Supersede(context.Context, string, time.Time, uuid.UUID, []byte, string) error {
	return nil
}
func (authTokens) RevokeActiveByFamily(context.Context, uuid.UUID, time.Time) error { return nil }

type authFamilies struct{}

func (authFamilies) Insert(context.Context, refreshtoken.TokenFamily) error { return nil }
func (authFamilies) Get(context.Context, uuid.UUID) (refreshtoken.TokenFamily, error) {
	return refreshtoken.TokenFamily{}, refreshtoken.ErrFamilyNotFound
}
func (authFamilies) IncrementAbuse(context.Context, uuid.UUID) (int, error) { return 0, nil }
func (authFamilies) ResetAbuse(context.Context, uuid.UUID) error            { return nil }
func (authFamilies) ExistsByUserAndSession(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}
func (authFamilies) Revoke(context.Context, uuid.UUID, time.Time, string) error { return nil }
func (authFamilies) RevokeAllByUserID(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (authFamilies) RevokeByUserAndSession(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}

type authHasher struct {
	stored   string
	password string
}

func (h *authHasher) Hash(password string) (string, error) { return "dummy-" + password[:4], nil }
func (h *authHasher) Compare(hash, password string) (bool, error) {
	return hash == h.stored && password == h.password, nil
}

type authSigner struct{}

func (authSigner) Sign(claims appauth.TokenClaims) (string, error) {
	return claims.Use + "." + claims.JTI.String(), nil
}
