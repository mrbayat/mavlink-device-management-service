package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appauth "mavlink-device-management-service/internal/application/auth"
	appchangepassword "mavlink-device-management-service/internal/application/changepassword"
	applogout "mavlink-device-management-service/internal/application/logout"
	apprefresh "mavlink-device-management-service/internal/application/refresh"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestLogin_SetsCookiesWithoutRawTokens(t *testing.T) {
	account := user.User{
		ID:           user.SuperadminID,
		Username:     "superadmin",
		PasswordHash: "stored",
		Role:         user.RoleSuperadmin,
		Status:       user.StatusActive,
	}
	users := &authUsers{row: account}
	svc := mustLoginService(t, users, &authHasher{password: "secret", stored: "stored"}, &authSigner{})
	h := newAuthHandler(t, svc, nil, nil, testCookies())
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
	body := decodeBody(t, w.Body.Bytes())
	assertNoRawTokens(t, body)
	if body["role"] != "SUPERADMIN" {
		t.Fatalf("body = %v", body)
	}
	if strings.Contains(w.Body.String(), "access.") {
		t.Fatal("raw token leaked into body")
	}
}

func TestLogin_UnauthorizedOnBadCredentials(t *testing.T) {
	users := &authUsers{}
	svc := mustLoginService(t, users, &authHasher{password: "secret", stored: "stored"}, &authSigner{})
	h := newAuthHandler(t, svc, nil, nil, config.AuthCookieConfig{
		AccessName: "management_access", RefreshName: "management_refresh",
		AccessPath: "/", RefreshPath: "/refresh",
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

func TestRefresh_SetsCookiesWithoutRawTokens(t *testing.T) {
	row := refreshtoken.RefreshToken{
		TokenHash: sha256Hex("presented-refresh"),
		JTI:       uuid.MustParse("01900000-0000-7000-8000-0000000000cc"),
		UserID:    user.SuperadminID,
		SessionID: uuid.MustParse("01900000-0000-7000-8000-0000000000bb"),
		Role:      user.RoleSuperadmin,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
		IsActive:  true,
		FamilyID:  ptrUUID(uuid.MustParse("01900000-0000-7000-8000-0000000000aa")),
	}
	tokens := &refreshTokens{row: row}
	families := &authFamiliesWith{family: refreshtoken.TokenFamily{
		FamilyID:  *row.FamilyID,
		CreatedAt: time.Now().UTC().Add(-time.Hour),
	}}
	refreshSvc := mustRefreshService(t, tokens, families, &authReplay{}, &authCipher{}, &refreshCodec{})
	h := newAuthHandler(t, mustLoginService(t, &authUsers{}, &authHasher{password: "secret", stored: "stored"}, &authSigner{}), refreshSvc, nil, testCookies())
	r := gin.New()
	r.POST("/api/management/v1/auth/refresh", h.Refresh)
	req := httptest.NewRequest(http.MethodPost, "/api/management/v1/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "management_refresh", Value: "presented-refresh"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	if len(w.Result().Cookies()) != 2 {
		t.Fatalf("cookies = %+v", w.Result().Cookies())
	}
	assertNoRawTokens(t, decodeBody(t, w.Body.Bytes()))
}

func TestLogout_ClearsCookies(t *testing.T) {
	sessions := &authFamiliesWith{exists: true}
	logoutSvc := mustLogoutService(t, sessions, &authUsers{})
	codec := &refreshCodec{access: appauth.TokenClaims{
		Use:       appauth.TokenUseAccess,
		Subject:   user.SuperadminID,
		Role:      user.RoleSuperadmin,
		SessionID: uuid.MustParse("01900000-0000-7000-8000-0000000000bb"),
		JTI:       uuid.MustParse("01900000-0000-7000-8000-0000000000ee"),
	}}
	h := newAuthHandler(t, mustLoginService(t, &authUsers{}, &authHasher{password: "secret", stored: "stored"}, &authSigner{}), nil, logoutSvc, testCookies())
	r := gin.New()
	r.POST("/api/management/v1/auth/logout", h.Logout)
	req := httptest.NewRequest(http.MethodPost, "/api/management/v1/auth/logout", nil)
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{
		UserID:    codec.access.Subject,
		Role:      codec.access.Role,
		SessionID: codec.access.SessionID,
	}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d", w.Code)
	}
	cleared := 0
	for _, c := range w.Result().Cookies() {
		if c.MaxAge < 0 {
			cleared++
		}
	}
	if cleared != 2 {
		t.Fatalf("cleared = %d cookies=%+v", cleared, w.Result().Cookies())
	}
}

func TestChangePassword_ClearsCookies(t *testing.T) {
	users := &authUsers{row: changePasswordAccount()}
	h := mustChangeAuth(t, users, &authFamiliesWith{exists: true})
	w := postChangePassword(t, h, `{"old_password":"secret","new_password":"newer-pass"}`, middleware.Principal{
		UserID:    user.SuperadminID,
		Role:      user.RoleSuperadmin,
		SessionID: uuid.MustParse("01900000-0000-7000-8000-0000000000bb"),
	})
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	cleared := 0
	for _, c := range w.Result().Cookies() {
		if c.MaxAge < 0 {
			cleared++
		}
	}
	if cleared != 2 {
		t.Fatalf("cleared = %d cookies=%+v", cleared, w.Result().Cookies())
	}
	if users.row.PasswordHash == "stored" {
		t.Fatal("password hash was not updated")
	}
}

func TestChangePassword_WrongPasswordUnauthorized(t *testing.T) {
	h := mustChangeAuth(t, &authUsers{row: changePasswordAccount()}, &authFamilies{})
	w := postChangePassword(t, h, `{"old_password":"nope","new_password":"newer-pass"}`, middleware.Principal{
		UserID: user.SuperadminID,
		Role:   user.RoleSuperadmin,
	})
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func changePasswordAccount() user.User {
	return user.User{
		ID:           user.SuperadminID,
		Username:     "superadmin",
		PasswordHash: "stored",
		Role:         user.RoleSuperadmin,
		Status:       user.StatusActive,
	}
}

func mustChangeAuth(t *testing.T, users *authUsers, sessions refreshtoken.FamilyRepository) *Auth {
	t.Helper()
	return NewAuth(
		mustLoginService(t, &authUsers{}, &authHasher{password: "secret", stored: "stored"}, &authSigner{}),
		nil,
		mustLogoutService(t, sessions, users),
		mustChangeService(t, users, sessions),
		response.New(),
		testCookies(),
	)
}

func postChangePassword(t *testing.T, h *Auth, body string, principal middleware.Principal) *httptest.ResponseRecorder {
	t.Helper()
	r := gin.New()
	r.POST("/change-password", h.ChangePassword)
	req := httptest.NewRequest(http.MethodPost, "/change-password", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), principal))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func testCookies() config.AuthCookieConfig {
	return config.AuthCookieConfig{
		AccessName:  "management_access",
		RefreshName: "management_refresh",
		AccessPath:  "/",
		RefreshPath: "/api/management/v1/auth/refresh",
	}
}

func newAuthHandler(t *testing.T, login *appauth.Service, refresh *apprefresh.Service, logout *applogout.Service, cookie config.AuthCookieConfig) *Auth {
	t.Helper()
	if refresh == nil {
		refresh = mustRefreshService(t, &authTokens{}, &authFamilies{}, &authReplay{}, &authCipher{}, &authSigner{})
	}
	if logout == nil {
		logout = mustLogoutService(t, &authFamilies{}, &authUsers{})
	}
	return NewAuth(login, refresh, logout, mustChangeService(t, &authUsers{}, &authFamilies{}), response.New(), cookie)
}

func mustChangeService(t *testing.T, users *authUsers, sessions refreshtoken.FamilyRepository) *appchangepassword.Service {
	t.Helper()
	svc, err := appchangepassword.NewService(users, sessions, authTx{}, &authHasher{password: "secret", stored: "stored"}, appchangepassword.Policy{
		MaxPasswordLength: 128,
		FailureThreshold:  5,
		LockDuration:      time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	return svc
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

type authUsers struct {
	row       user.User
	inserted  *user.User
	insertErr error
	list      []user.User
	lastList  *user.ListFilter
}

func (f *authUsers) Insert(_ context.Context, u user.User) error {
	if f.insertErr != nil {
		return f.insertErr
	}
	copied := u
	f.inserted = &copied
	return nil
}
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
func (f *authUsers) List(_ context.Context, filter user.ListFilter) ([]user.User, int, error) {
	copied := filter
	f.lastList = &copied
	out := make([]user.User, 0, len(f.list))
	return append(out, f.list...), len(f.list), nil
}
func (f *authUsers) TouchLastActivity(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *authUsers) TouchLastLogout(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *authUsers) SetPresence(context.Context, uuid.UUID, bool, time.Time) error { return nil }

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
func (authFamilies) RevokeAllForDisabledAccount(context.Context, uuid.UUID, time.Time) error {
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
func (authSigner) ParseRefresh(string, time.Time) (appauth.TokenClaims, error) {
	return appauth.TokenClaims{}, errors.New("invalid token")
}
func (authSigner) ParseAccess(string, time.Time) (appauth.TokenClaims, error) {
	return appauth.TokenClaims{}, errors.New("invalid token")
}

type refreshCodec struct {
	access appauth.TokenClaims
}

func (c *refreshCodec) Sign(claims appauth.TokenClaims) (string, error) {
	return claims.Use + "." + claims.JTI.String(), nil
}
func (c *refreshCodec) ParseRefresh(compact string, _ time.Time) (appauth.TokenClaims, error) {
	if compact != "presented-refresh" && compact != "successor-refresh" {
		return appauth.TokenClaims{}, errors.New("invalid token")
	}
	return appauth.TokenClaims{
		Use:       appauth.TokenUseRefresh,
		Subject:   user.SuperadminID,
		Role:      user.RoleSuperadmin,
		SessionID: uuid.MustParse("01900000-0000-7000-8000-0000000000bb"),
		JTI:       uuid.MustParse("01900000-0000-7000-8000-0000000000cc"),
		IssuedAt:  time.Now().UTC().Add(-time.Minute),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}, nil
}
func (c *refreshCodec) ParseAccess(compact string, _ time.Time) (appauth.TokenClaims, error) {
	if compact == "" || c.access.Subject == uuid.Nil {
		return appauth.TokenClaims{}, errors.New("invalid token")
	}
	return c.access, nil
}

type refreshTokens struct {
	row      refreshtoken.RefreshToken
	inserted *refreshtoken.RefreshToken
}

func (f *refreshTokens) GetByJTIForUpdate(context.Context, uuid.UUID) (refreshtoken.RefreshToken, error) {
	return f.row, nil
}
func (f *refreshTokens) HeadGeneration(context.Context, uuid.UUID) (int, error) { return 0, nil }
func (f *refreshTokens) Insert(_ context.Context, token refreshtoken.RefreshToken) error {
	f.inserted = &token
	return nil
}
func (f *refreshTokens) Supersede(context.Context, string, time.Time, uuid.UUID, []byte, string) error {
	return nil
}
func (f *refreshTokens) RevokeActiveByFamily(context.Context, uuid.UUID, time.Time) error { return nil }

type authFamiliesWith struct {
	authFamilies
	family refreshtoken.TokenFamily
	exists bool
}

func (f *authFamiliesWith) Get(context.Context, uuid.UUID) (refreshtoken.TokenFamily, error) {
	return f.family, nil
}
func (f *authFamiliesWith) ExistsByUserAndSession(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return f.exists, nil
}
func (f *authFamiliesWith) ResetAbuse(context.Context, uuid.UUID) error { return nil }

type authReplay struct{}

func (authReplay) Get(context.Context, uuid.UUID) (string, bool, error) { return "", false, nil }
func (authReplay) Save(context.Context, uuid.UUID, string, time.Duration) error {
	return nil
}

type authCipher struct{}

func (authCipher) KeyID() string { return "v1" }
func (authCipher) Encrypt(string, []byte) ([]byte, error) {
	return []byte("sealed"), nil
}
func (authCipher) Decrypt([]byte, string, []byte) (string, error) {
	return "", errors.New("sealed")
}

func mustRefreshService(t *testing.T, tokens refreshtoken.RefreshTokenRepository, families refreshtoken.FamilyRepository, replay apprefresh.ReplayCache, cipher apprefresh.SuccessorCipher, codec appauth.TokenCodec) *apprefresh.Service {
	t.Helper()
	svc, err := apprefresh.NewService(codec, tokens, families, authTx{}, replay, cipher, apprefresh.Policy{
		AccessTTL:      time.Minute,
		RefreshTTL:     time.Hour,
		ReplayTTL:      time.Hour,
		GraceWindow:    time.Hour,
		Family:         apprefresh.FamilyPolicy{Enabled: true, MaxAge: 24 * time.Hour, AbuseThreshold: 3},
		SessionBinding: refreshtoken.SessionBindingLog,
	})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func mustLogoutService(t *testing.T, sessions refreshtoken.FamilyRepository, users user.Repository) *applogout.Service {
	t.Helper()
	svc, err := applogout.NewService(sessions, users, authTx{})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func ptrUUID(id uuid.UUID) *uuid.UUID { return &id }

func decodeBody(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func assertNoRawTokens(t *testing.T, body map[string]any) {
	t.Helper()
	if _, ok := body["access_token"]; ok {
		t.Fatal("body contains access_token")
	}
	if _, ok := body["refresh_token"]; ok {
		t.Fatal("body contains refresh_token")
	}
}
