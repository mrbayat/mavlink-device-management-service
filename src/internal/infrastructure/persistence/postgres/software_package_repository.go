package postgres

import (
	"context"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/softwarepackage"
)

// SoftwarePackageRepository is the PostgreSQL SoftwarePackageRepository port.
type SoftwarePackageRepository struct {
	pool *Pool
}

// NewSoftwarePackageRepository uses the single existing pool.
func NewSoftwarePackageRepository(pool *Pool) *SoftwarePackageRepository {
	return &SoftwarePackageRepository{pool: pool}
}

// Create inserts one active package. A duplicate type/os/version is a domain conflict.
func (r *SoftwarePackageRepository) Create(ctx context.Context, pkg softwarepackage.Package) error {
	_, err := r.pool.exec(ctx, sqlSoftwarePackageInsert,
		pkg.ID,
		pkg.Name,
		pkg.Description,
		string(pkg.SoftwareType),
		string(pkg.OSType),
		pkg.Version,
		string(pkg.Status),
		pkg.Checksum,
		pkg.BinaryData,
		pkg.OriginalFilename,
		pkg.ContentType,
		pkg.FileSize,
		pkg.CreatedAt,
		pkg.UpdatedAt,
		pkg.DeactivatedAt,
		pkg.CreatedBy,
		pkg.UpdatedBy,
		pkg.DeactivatedBy,
	)
	if isUniqueViolation(err) {
		return domain.ErrSoftwarePackageConflict
	}
	return err
}
