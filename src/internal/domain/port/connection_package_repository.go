package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/connection"
)

// ConnectionPackageRepository stores generated connection zip packages.
type ConnectionPackageRepository interface {
	Create(ctx context.Context, pkg connection.Package) error
	GetWithBinary(ctx context.Context, id uuid.UUID) (connection.Package, error)
	MarkUsed(ctx context.Context, pkg connection.Package) error
}
