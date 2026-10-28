package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appsetpassword "mavlink-device-management-service/internal/application/setpassword"
	appuserstatus "mavlink-device-management-service/internal/application/userstatus"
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
	return NewUsers(mustSetService(t, users), mustStatusService(t, users), response.New())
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
