package listroles_test

import (
	"context"
	"testing"

	"mavlink-device-management-service/internal/application/listroles"
	"mavlink-device-management-service/internal/domain/user"
)

func TestList_ReturnsAssignableFromRepo(t *testing.T) {
	t.Parallel()
	svc, err := listroles.NewService(&memRoles{rows: []user.CatalogRole{
		{Name: user.RoleAdmin, Description: "a", Assignable: true},
		{Name: user.RoleOperator, Description: "o", Assignable: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != user.RoleAdmin || got[1].Name != user.RoleOperator {
		t.Fatalf("%+v", got)
	}
}

func TestNewService_RequiresRepo(t *testing.T) {
	t.Parallel()
	if _, err := listroles.NewService(nil); err == nil {
		t.Fatal("expected error")
	}
}

type memRoles struct {
	rows []user.CatalogRole
}

func (m *memRoles) ListAssignable(context.Context) ([]user.CatalogRole, error) {
	return m.rows, nil
}
