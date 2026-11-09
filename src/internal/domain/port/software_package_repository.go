package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/softwarepackage"
)

// SoftwarePackageRepository stores installable Agent and GCS Connector packages.
type SoftwarePackageRepository interface {
	Create(ctx context.Context, pkg softwarepackage.Package) error
	Get(ctx context.Context, id uuid.UUID) (softwarepackage.Package, error)
	GetWithBinary(ctx context.Context, id uuid.UUID) (softwarepackage.Package, error)
	GetLatestWithBinary(ctx context.Context, softwareType softwarepackage.SoftwareType, osType softwarepackage.OSType) (softwarepackage.Package, error)
	Update(ctx context.Context, pkg softwarepackage.Package) error
	ClearLatest(ctx context.Context, softwareType softwarepackage.SoftwareType, osType softwarepackage.OSType) error
	List(ctx context.Context, filter softwarepackage.ListFilter) ([]softwarepackage.Package, int, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
