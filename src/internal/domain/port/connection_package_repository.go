package port

import (
	"context"

	"mavlink-device-management-service/internal/domain/connection"
)

// ConnectionPackageRepository stores generated connection zip packages.
type ConnectionPackageRepository interface {
	Create(ctx context.Context, pkg connection.Package) error
}
