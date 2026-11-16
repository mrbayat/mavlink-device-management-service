package port

import (
	"context"

	"mavlink-device-management-service/internal/domain/user"
)

// UserRoleRepository loads management role catalog rows.
type UserRoleRepository interface {
	// ListAssignable returns roles that may be assigned when creating users.
	ListAssignable(ctx context.Context) ([]user.CatalogRole, error)
}
