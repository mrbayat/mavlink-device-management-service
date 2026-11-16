package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"mavlink-device-management-service/internal/application/listroles"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/handler"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestRolesList(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	svc, err := listroles.NewService(&memRoles{rows: []user.CatalogRole{
		{Name: user.RoleAdmin, Description: "Admin role", Assignable: true},
		{Name: user.RoleOperator, Description: "Operator role", Assignable: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewRoles(svc, response.New())
	r := gin.New()
	r.GET("/roles", h.List)

	req := httptest.NewRequest(http.MethodGet, "/roles", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}

	var got []dto.RoleResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d body=%s", len(got), w.Body.String())
	}
	if got[0].Name != string(user.RoleAdmin) || got[0].Description == "" {
		t.Fatalf("first=%+v", got[0])
	}
	if got[1].Name != string(user.RoleOperator) || got[1].Description == "" {
		t.Fatalf("second=%+v", got[1])
	}
}

type memRoles struct {
	rows []user.CatalogRole
}

func (m *memRoles) ListAssignable(context.Context) ([]user.CatalogRole, error) {
	out := make([]user.CatalogRole, len(m.rows))
	copy(out, m.rows)
	return out, nil
}
