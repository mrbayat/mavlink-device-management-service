package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/identity"
)

// IdentityRepository stores identities.
type IdentityRepository interface {
	Create(ctx context.Context, id identity.Identity) error
	Update(ctx context.Context, id identity.Identity) error
	Get(ctx context.Context, id uuid.UUID) (identity.Identity, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter identity.ListFilter) ([]identity.Identity, error)
	ListAll(ctx context.Context) ([]identity.Identity, error)
}
