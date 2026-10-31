package port

import (
	"context"

	"mavlink-device-management-service/internal/domain/softwarepackage"
)

// SoftwarePackageRepository stores installable Agent and GCS Connector packages.
type SoftwarePackageRepository interface {
	Create(ctx context.Context, pkg softwarepackage.Package) error
	List(ctx context.Context, filter softwarepackage.ListFilter) ([]softwarepackage.Package, error)
}
