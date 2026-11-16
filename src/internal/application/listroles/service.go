package listroles

import (
	"context"
	"errors"

	"mavlink-device-management-service/internal/domain/port"
	"mavlink-device-management-service/internal/domain/user"
)

// Service lists assignable roles from the user_roles catalog.
type Service struct {
	roles port.UserRoleRepository
}

// NewService wires the role catalog repository.
func NewService(roles port.UserRoleRepository) (*Service, error) {
	if roles == nil {
		return nil, errors.New("user role repository is required")
	}
	return &Service{roles: roles}, nil
}

// List returns assignable management roles from Postgres.
func (s *Service) List(ctx context.Context) ([]user.CatalogRole, error) {
	return s.roles.ListAssignable(ctx)
}
