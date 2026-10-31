package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/grant"
)

// GrantRepository stores grants.
type GrantRepository interface {
	Create(ctx context.Context, g grant.Grant) error
	Update(ctx context.Context, g grant.Grant) error
	Get(ctx context.Context, id uuid.UUID) (grant.Grant, error)
	ExistsByIdentity(ctx context.Context, identityID uuid.UUID) (bool, error)
	List(ctx context.Context, filter grant.ListFilter) ([]grant.Grant, error)
	ListAll(ctx context.Context) ([]grant.Grant, error)
}
