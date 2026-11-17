package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appcreateuser "mavlink-device-management-service/internal/application/createuser"
	applistusers "mavlink-device-management-service/internal/application/listusers"
	appsetpassword "mavlink-device-management-service/internal/application/setpassword"
	appuserstatus "mavlink-device-management-service/internal/application/userstatus"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestUsersSetPassword_SuccessDoesNotClearCookies(t *testing.T) {
	targetID := uuid.MustParse("01900000-0000-7000-8000-00000000000b")
	target := user.User{
		ID:           targetID,
		Username:     "ada",
		PasswordHash: "stored",
		Role:         user.RoleAdmin,
		Status:       user.StatusActive,
	}
	users := &authUsers{row: target}
	h := newUsersHandler(t, users)
	r := gin.New()
	r.POST("/api/management/v1/users/:userId/password", h.SetPassword)
	req := httptest.NewRequest(http.MethodPost, "/api/management/v1/users/"+targetID.String()+"/password", strings.NewReader(`{"new_password":"newer-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{
		UserID: user.SuperadminID,
		Role:   user.RoleSuperadmin,
	}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(w.Result().Cookies()) != 0 {
		t.Fatalf("caller cookies were modified: %+v", w.Result().Cookies())
	}
	if users.row.PasswordHash == "stored" {
		t.Fatal("target password was not updated")
	}
}

func TestUsersSetPassword_SelfForbidden(t *testing.T) {
	target := user.User{
		ID:           user.SuperadminID,
		Role:         user.RoleSuperadmin,
		PasswordHash: "stored",
		Status:       user.StatusActive,
	}
	h := newUsersHandler(t, &authUsers{row: target})
	r := gin.New()
	r.POST("/users/:userId/password", h.SetPassword)
	req := httptest.NewRequest(http.MethodPost, "/users/"+user.SuperadminID.String()+"/password", strings.NewReader(`{"new_password":"newer-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{
		UserID: user.SuperadminID,
		Role:   user.RoleSuperadmin,
	}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestUsersSetPassword_AdminCannotSetSuperadmin(t *testing.T) {
	target := user.User{
		ID:           uuid.MustParse("01900000-0000-7000-8000-00000000000b"),
		Role:         user.RoleSuperadmin,
		PasswordHash: "stored",
		Status:       user.StatusActive,
	}
	h := newUsersHandler(t, &authUsers{row: target})
	r := gin.New()
	r.POST("/users/:userId/password", h.SetPassword)
	req := httptest.NewRequest(http.MethodPost, "/users/"+target.ID.String()+"/password", strings.NewReader(`{"new_password":"newer-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{
		UserID: user.SuperadminID,
		Role:   user.RoleAdmin,
	}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestUsersSetPassword_BadUUID(t *testing.T) {
	h := newUsersHandler(t, &authUsers{})
	r := gin.New()
	r.POST("/users/:userId/password", h.SetPassword)
	req := httptest.NewRequest(http.MethodPost, "/users/not-a-uuid/password", strings.NewReader(`{"new_password":"newer-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{UserID: user.SuperadminID, Role: user.RoleSuperadmin}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestUsersDeactivate_SuccessDoesNotClearCookies(t *testing.T) {
	targetID := uuid.MustParse("01900000-0000-7000-8000-00000000000b")
	users := &authUsers{row: operatorUser(targetID, user.RoleAdmin, user.StatusActive)}
	w := postUserStatus(t, newUsersHandler(t, users), targetID, "deactivate", `{}`, superadminPrincipal())
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(w.Result().Cookies()) != 0 {
		t.Fatalf("caller cookies were modified: %+v", w.Result().Cookies())
	}
	if users.row.Status != user.StatusInactive {
		t.Fatalf("status = %s", users.row.Status)
	}
}

func TestUsersDeactivate_SelfForbidden(t *testing.T) {
	w := postUserStatus(t, newUsersHandler(t, &authUsers{
		row: operatorUser(user.SuperadminID, user.RoleSuperadmin, user.StatusActive),
	}), user.SuperadminID, "deactivate", `{}`, superadminPrincipal())
	if w.Code != http.StatusForbidden || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestUsersDeactivate_AdminCannotChangeSuperadmin(t *testing.T) {
	targetID := uuid.MustParse("01900000-0000-7000-8000-00000000000b")
	w := postUserStatus(t, newUsersHandler(t, &authUsers{
		row: operatorUser(targetID, user.RoleSuperadmin, user.StatusActive),
	}), targetID, "deactivate", `{}`, middleware.Principal{
		UserID: user.SuperadminID,
		Role:   user.RoleAdmin,
	})
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestUsersDeactivate_AlreadyInactiveConflict(t *testing.T) {
	targetID := uuid.MustParse("01900000-0000-7000-8000-00000000000b")
	w := postUserStatus(t, newUsersHandler(t, &authUsers{
		row: operatorUser(targetID, user.RoleAdmin, user.StatusInactive),
	}), targetID, "deactivate", `{}`, superadminPrincipal())
	if w.Code != http.StatusConflict || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestUsersActivate_Success(t *testing.T) {
	targetID := uuid.MustParse("01900000-0000-7000-8000-00000000000b")
	users := &authUsers{row: operatorUser(targetID, user.RoleAdmin, user.StatusInactive)}
	w := postUserStatus(t, newUsersHandler(t, users), targetID, "activate", `{}`, superadminPrincipal())
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if users.row.Status != user.StatusActive {
		t.Fatalf("status = %s", users.row.Status)
	}
}

func TestUsersActivate_AlreadyActiveConflict(t *testing.T) {
	targetID := uuid.MustParse("01900000-0000-7000-8000-00000000000b")
	w := postUserStatus(t, newUsersHandler(t, &authUsers{
		row: operatorUser(targetID, user.RoleAdmin, user.StatusActive),
	}), targetID, "activate", `{}`, superadminPrincipal())
	if w.Code != http.StatusConflict {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestUsersCreate_AdminCreatesAdmin(t *testing.T) {
	users := &authUsers{}
	w := postCreateUser(t, newUsersHandler(t, users), `{"username":"Ada","password":"secret-pass","fullname":"Ada Lovelace","role":"ADMIN"}`, middleware.Principal{
		UserID: user.SuperadminID,
		Role:   user.RoleAdmin,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(w.Result().Cookies()) != 0 {
		t.Fatalf("caller cookies were modified: %+v", w.Result().Cookies())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["username"] != "ada" || body["fullname"] != "Ada Lovelace" || body["role"] != "ADMIN" || body["status"] != "ACTIVE" {
		t.Fatalf("body=%v", body)
	}
	if body["id"] == nil || body["created_at"] == nil || body["online"] != false || body["last_activity_at"] != nil || body["last_login"] != nil || body["last_logout"] != nil || len(body) != 10 {
		t.Fatalf("body=%v", body)
	}
	if users.inserted == nil {
		t.Fatal("insert was not called")
	}
	if users.inserted.PasswordHash == "secret-pass" || users.inserted.PasswordHash == "" {
		t.Fatalf("hash = %q", users.inserted.PasswordHash)
	}
}

func TestUsersCreate_AdminCannotCreateSuperadmin(t *testing.T) {
	users := &authUsers{}
	w := postCreateUser(t, newUsersHandler(t, users), `{"username":"root","password":"secret-pass","fullname":"Root","role":"SUPERADMIN"}`, middleware.Principal{
		UserID: user.SuperadminID,
		Role:   user.RoleAdmin,
	})
	if w.Code != http.StatusForbidden || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
	if users.inserted != nil {
		t.Fatal("insert was called")
	}
}

func TestUsersCreate_SuperadminCreatesSuperadmin(t *testing.T) {
	users := &authUsers{}
	w := postCreateUser(t, newUsersHandler(t, users), `{"username":"root","password":"secret-pass","fullname":"Root Operator","role":"SUPERADMIN"}`, superadminPrincipal())
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if users.inserted == nil || users.inserted.Role != user.RoleSuperadmin {
		t.Fatalf("inserted = %+v", users.inserted)
	}
}

func TestUsersCreate_UsernameConflict(t *testing.T) {
	users := &authUsers{insertErr: domain.ErrUsernameConflict}
	w := postCreateUser(t, newUsersHandler(t, users), `{"username":"ada","password":"secret-pass","fullname":"Ada Lovelace","role":"ADMIN"}`, superadminPrincipal())
	if w.Code != http.StatusConflict || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestUsersCreate_InvalidFields(t *testing.T) {
	cases := []string{
		`{"username":"---","password":"secret-pass","fullname":"Ada","role":"ADMIN"}`,
		`{"username":"ada","password":"","fullname":"Ada","role":"ADMIN"}`,
		`{"username":"ada","password":"secret-pass","fullname":"","role":"ADMIN"}`,
		`{"username":"ada","password":"secret-pass","fullname":"Ada","role":"VIEWER"}`,
	}
	for _, body := range cases {
		w := postCreateUser(t, newUsersHandler(t, &authUsers{}), body, superadminPrincipal())
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status=%d body=%s for %s", w.Code, w.Body.String(), body)
		}
	}
}

func TestUsersCreate_ExtraFieldBadRequest(t *testing.T) {
	w := postCreateUser(t, newUsersHandler(t, &authUsers{}), `{"username":"ada","password":"secret-pass","fullname":"Ada","role":"ADMIN","extra":true}`, superadminPrincipal())
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestUsersList_AdminSeesSuperadminWithoutHash(t *testing.T) {
	newer := operatorUser(uuid.MustParse("01900000-0000-7000-8000-0000000000bb"), user.RoleSuperadmin, user.StatusActive)
	newer.Username = "root"
	newer.Fullname = "Root"
	newer.PasswordHash = "hashed-secret"
	older := operatorUser(uuid.MustParse("01900000-0000-7000-8000-0000000000aa"), user.RoleAdmin, user.StatusActive)
	older.Username = "ada"
	older.Fullname = "Ada"
	older.PasswordHash = "hashed-secret"
	users := &authUsers{list: []user.User{newer, older}}
	w := getUsers(t, newUsersHandler(t, users), "/users", middleware.Principal{UserID: older.ID, Role: user.RoleAdmin})
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["page"] != float64(1) || body["limit"] != float64(20) {
		t.Fatalf("page/limit = %v", body)
	}
	items, _ := body["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("items = %v", body["items"])
	}
	first, _ := items[0].(map[string]any)
	if first["username"] != "root" || first["role"] != "SUPERADMIN" {
		t.Fatalf("first = %v", first)
	}
	if _, ok := first["password_hash"]; ok {
		t.Fatal("hash leaked")
	}
	if _, ok := first["password"]; ok {
		t.Fatal("password leaked")
	}
	if first["online"] != false {
		t.Fatalf("online=%v", first["online"])
	}
	for _, key := range []string{"last_activity_at", "last_login", "last_logout"} {
		if _, ok := first[key]; !ok {
			t.Fatalf("missing %s", key)
		}
	}
}

func TestUsersList_EmptyItems(t *testing.T) {
	w := getUsers(t, newUsersHandler(t, &authUsers{}), "/users", superadminPrincipal())
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"items":[]`) {
		t.Fatalf("body=%s", w.Body.String())
	}
}

func TestUsersList_InvalidQuery(t *testing.T) {
	cases := []string{
		"/users?role=OPERATOR",
		"/users?status=LOCKED",
		"/users?page=0",
		"/users?limit=-1",
		"/users?limit=9999",
		"/users?online=maybe",
	}
	for _, path := range cases {
		w := getUsers(t, newUsersHandler(t, &authUsers{}), path, superadminPrincipal())
		if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
			t.Fatalf("%s status=%d body=%q", path, w.Code, w.Body.String())
		}
	}
}

func TestUsersList_OnlineQuery(t *testing.T) {
	at := time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC)
	online := operatorUser(uuid.MustParse("01900000-0000-7000-8000-0000000000aa"), user.RoleAdmin, user.StatusActive)
	online.Username = "ada"
	online.Fullname = "Ada"
	online.Online = true
	online.LastActivityAt = &at
	users := &authUsers{list: []user.User{online}}
	w := getUsers(t, newUsersHandler(t, users), "/users?online=true", superadminPrincipal())
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if users.lastList == nil || users.lastList.Online == nil || !*users.lastList.Online {
		t.Fatalf("lastList = %+v", users.lastList)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	items, _ := body["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items=%v", body["items"])
	}
	first, _ := items[0].(map[string]any)
	if first["online"] != true {
		t.Fatalf("online=%v", first["online"])
	}
	if first["last_activity_at"] != "2026-11-16T10:00:00Z" {
		t.Fatalf("last_activity_at=%v", first["last_activity_at"])
	}
	for _, key := range []string{"last_login", "last_logout"} {
		if first[key] != nil {
			t.Fatalf("%s=%v", key, first[key])
		}
	}
}

func TestUsersDeactivate_ExtraFieldBadRequest(t *testing.T) {
	targetID := uuid.MustParse("01900000-0000-7000-8000-00000000000b")
	w := postUserStatus(t, newUsersHandler(t, &authUsers{
		row: operatorUser(targetID, user.RoleAdmin, user.StatusActive),
	}), targetID, "deactivate", `{"extra":true}`, superadminPrincipal())
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", w.Code)
	}
}

func newUsersHandler(t *testing.T, users *authUsers) *Users {
	t.Helper()
	return NewUsers(
		mustCreateService(t, users),
		mustSetService(t, users),
		mustStatusService(t, users),
		mustListService(t, users),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
}

func getUsers(t *testing.T, h *Users, path string, principal middleware.Principal) *httptest.ResponseRecorder {
	t.Helper()
	r := gin.New()
	r.GET("/users", h.List)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req = req.WithContext(middleware.WithPrincipal(req.Context(), principal))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func postCreateUser(t *testing.T, h *Users, body string, principal middleware.Principal) *httptest.ResponseRecorder {
	t.Helper()
	r := gin.New()
	r.POST("/users", h.Create)
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), principal))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func postUserStatus(t *testing.T, h *Users, targetID uuid.UUID, action, body string, principal middleware.Principal) *httptest.ResponseRecorder {
	t.Helper()
	r := gin.New()
	r.POST("/users/:userId/deactivate", h.Deactivate)
	r.POST("/users/:userId/activate", h.Activate)
	req := httptest.NewRequest(http.MethodPost, "/users/"+targetID.String()+"/"+action, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), principal))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func operatorUser(id uuid.UUID, role user.Role, status user.Status) user.User {
	return user.User{ID: id, Role: role, PasswordHash: "stored", Status: status}
}

func superadminPrincipal() middleware.Principal {
	return middleware.Principal{UserID: user.SuperadminID, Role: user.RoleSuperadmin}
}

func mustSetService(t *testing.T, users *authUsers) *appsetpassword.Service {
	t.Helper()
	svc, err := appsetpassword.NewService(users, &authFamilies{}, authTx{}, &authHasher{password: "secret", stored: "stored"}, appsetpassword.Policy{MaxPasswordLength: 128})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func mustStatusService(t *testing.T, users *authUsers) *appuserstatus.Service {
	t.Helper()
	svc, err := appuserstatus.NewService(users, &authFamilies{}, authTx{})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func mustCreateService(t *testing.T, users *authUsers) *appcreateuser.Service {
	t.Helper()
	svc, err := appcreateuser.NewService(users, &authHasher{password: "secret", stored: "stored"}, appcreateuser.Policy{MaxPasswordLength: 128})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func mustListService(t *testing.T, users *authUsers) *applistusers.Service {
	t.Helper()
	svc, err := applistusers.NewService(users)
	if err != nil {
		t.Fatal(err)
	}
	return svc
}
