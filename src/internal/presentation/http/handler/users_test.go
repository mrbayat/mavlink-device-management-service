package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appsetpassword "mavlink-device-management-service/internal/application/setpassword"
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
	h := NewUsers(mustSetService(t, users), response.New())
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
	h := NewUsers(mustSetService(t, &authUsers{row: target}), response.New())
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
	h := NewUsers(mustSetService(t, &authUsers{row: target}), response.New())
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
	h := NewUsers(mustSetService(t, &authUsers{}), response.New())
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

func mustSetService(t *testing.T, users *authUsers) *appsetpassword.Service {
	t.Helper()
	svc, err := appsetpassword.NewService(users, &authFamilies{}, authTx{}, &authHasher{password: "secret", stored: "stored"}, appsetpassword.Policy{MaxPasswordLength: 128})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}
