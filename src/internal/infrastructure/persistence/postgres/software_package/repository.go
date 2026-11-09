package softwarepackage

import (
	"context"
	"errors"
	"fmt"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mavlink-device-management-service/internal/domain"
	domsoftwarepackage "mavlink-device-management-service/internal/domain/softwarepackage"
)

// SoftwarePackageRepository is the PostgreSQL SoftwarePackageRepository port.
type SoftwarePackageRepository struct {
	pool *pg.Pool
}

// NewSoftwarePackageRepository uses the single existing pool.
func NewSoftwarePackageRepository(pool *pg.Pool) *SoftwarePackageRepository {
	return &SoftwarePackageRepository{pool: pool}
}

// Create inserts one active package. A duplicate type/os/version is a domain conflict.
func (r *SoftwarePackageRepository) Create(ctx context.Context, pkg domsoftwarepackage.Package) error {
	_, err := r.pool.Exec(ctx, sqlSoftwarePackageInsert,
		pkg.ID,
		pkg.Name,
		pkg.Description,
		string(pkg.SoftwareType),
		string(pkg.OSType),
		pkg.Version,
		string(pkg.Status),
		pkg.IsLatest,
		pkg.Checksum,
		pkg.BinaryData,
		pkg.OriginalFilename,
		pkg.ContentType,
		string(pkg.FileFormat),
		pkg.FileSize,
		pkg.CreatedAt,
		pkg.UpdatedAt,
		pkg.DeactivatedAt,
		pkg.CreatedBy,
		pkg.UpdatedBy,
		pkg.DeactivatedBy,
	)
	if pg.IsUniqueViolation(err) {
		return domain.ErrSoftwarePackageConflict
	}
	return err
}

// Get returns one package without the binary payload, or ErrSoftwarePackageNotFound.
func (r *SoftwarePackageRepository) Get(ctx context.Context, id uuid.UUID) (domsoftwarepackage.Package, error) {
	got, err := scanSoftwarePackageGet(r.pool.QueryRow(ctx, sqlSoftwarePackageGet, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domsoftwarepackage.Package{}, domain.ErrSoftwarePackageNotFound
	}
	return got, err
}

// GetWithBinary returns one package including binary_data, or ErrSoftwarePackageNotFound.
func (r *SoftwarePackageRepository) GetWithBinary(ctx context.Context, id uuid.UUID) (domsoftwarepackage.Package, error) {
	got, err := scanSoftwarePackageWithBinary(r.pool.QueryRow(ctx, sqlSoftwarePackageGetWithBinary, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domsoftwarepackage.Package{}, domain.ErrSoftwarePackageNotFound
	}
	return got, err
}

// GetLatestWithBinary returns the ACTIVE is_latest package for a type/os pair, with binary_data.
func (r *SoftwarePackageRepository) GetLatestWithBinary(
	ctx context.Context,
	softwareType domsoftwarepackage.SoftwareType,
	osType domsoftwarepackage.OSType,
) (domsoftwarepackage.Package, error) {
	got, err := scanSoftwarePackageWithBinary(
		r.pool.QueryRow(ctx, sqlSoftwarePackageGetLatestWithBinary, string(softwareType), string(osType)),
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domsoftwarepackage.Package{}, domain.ErrSoftwarePackageNotFound
	}
	return got, err
}

// Update stores activate or deactivate fields. It does not insert a new row.
func (r *SoftwarePackageRepository) Update(ctx context.Context, pkg domsoftwarepackage.Package) error {
	tag, err := r.pool.Exec(ctx, sqlSoftwarePackageUpdate,
		pkg.ID,
		string(pkg.Status),
		pkg.UpdatedAt,
		pkg.DeactivatedAt,
		pkg.UpdatedBy,
		pkg.DeactivatedBy,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrSoftwarePackageNotFound
	}
	return nil
}

// ClearLatest marks every latest package in a (software_type, os_type) family as not latest.
func (r *SoftwarePackageRepository) ClearLatest(ctx context.Context, softwareType domsoftwarepackage.SoftwareType, osType domsoftwarepackage.OSType) error {
	_, err := r.pool.Exec(ctx, sqlSoftwarePackageClearLatest, string(softwareType), string(osType))
	return err
}

// Delete permanently removes one package row.
func (r *SoftwarePackageRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, sqlSoftwarePackageDelete, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrSoftwarePackageNotFound
	}
	return nil
}

// List returns a page ordered by created_at descending, then id descending, and the total matching row count.
// Binary payloads are not loaded.
func (r *SoftwarePackageRepository) List(ctx context.Context, filter domsoftwarepackage.ListFilter) ([]domsoftwarepackage.Package, int, error) {
	where, filterArgs := softwarePackageListWhere(filter)
	count, err := pg.QueryCount(ctx, r.pool, "SELECT COUNT(*) FROM software_packages"+where, filterArgs...)
	if err != nil {
		return nil, 0, err
	}
	q, args := softwarePackageListQuery(filter)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domsoftwarepackage.Package, error) {
		return scanSoftwarePackageList(row)
	})
	return items, count, err
}

func softwarePackageListWhere(filter domsoftwarepackage.ListFilter) (string, []any) {
	var b strings.Builder
	args := make([]any, 0, 6)
	n := 1
	and := func(cond string, v any) {
		if n == 1 {
			b.WriteString(" WHERE ")
		} else {
			b.WriteString(" AND ")
		}
		fmt.Fprintf(&b, cond, n)
		args = append(args, v)
		n++
	}
	if filter.SoftwareType != "" {
		and("software_type = $%d", string(filter.SoftwareType))
	}
	if filter.OSType != "" {
		and("os_type = $%d", string(filter.OSType))
	}
	if filter.Version != "" {
		and("version = $%d", filter.Version)
	}
	if filter.Status != "" {
		and("status = $%d", string(filter.Status))
	}
	if filter.IsLatest != nil {
		and("is_latest = $%d", *filter.IsLatest)
	}
	return b.String(), args
}

func softwarePackageListQuery(filter domsoftwarepackage.ListFilter) (string, []any) {
	where, filterArgs := softwarePackageListWhere(filter)
	n := len(filterArgs)
	q := sqlSoftwarePackageList + where + fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", n+1, n+2)
	args := append(append([]any{}, filterArgs...), filter.Limit, filter.Offset)
	return q, args
}

func scanSoftwarePackageGet(row pg.RowScanner) (domsoftwarepackage.Package, error) {
	var pkg domsoftwarepackage.Package
	var softwareType, osType, status, fileFormat string
	if err := row.Scan(
		&pkg.ID,
		&pkg.Name,
		&pkg.Description,
		&softwareType,
		&osType,
		&pkg.Version,
		&status,
		&pkg.IsLatest,
		&pkg.Checksum,
		&pkg.OriginalFilename,
		&pkg.ContentType,
		&fileFormat,
		&pkg.FileSize,
		&pkg.CreatedAt,
		&pkg.UpdatedAt,
		&pkg.DeactivatedAt,
		&pkg.CreatedBy,
		&pkg.UpdatedBy,
		&pkg.DeactivatedBy,
	); err != nil {
		return domsoftwarepackage.Package{}, err
	}
	return finishSoftwarePackageScan(&pkg, softwareType, osType, status, fileFormat), nil
}

func scanSoftwarePackageWithBinary(row pg.RowScanner) (domsoftwarepackage.Package, error) {
	var pkg domsoftwarepackage.Package
	var softwareType, osType, status, fileFormat string
	if err := row.Scan(
		&pkg.ID,
		&pkg.Name,
		&pkg.Description,
		&softwareType,
		&osType,
		&pkg.Version,
		&status,
		&pkg.IsLatest,
		&pkg.Checksum,
		&pkg.BinaryData,
		&pkg.OriginalFilename,
		&pkg.ContentType,
		&fileFormat,
		&pkg.FileSize,
		&pkg.CreatedAt,
		&pkg.UpdatedAt,
		&pkg.DeactivatedAt,
		&pkg.CreatedBy,
		&pkg.UpdatedBy,
		&pkg.DeactivatedBy,
	); err != nil {
		return domsoftwarepackage.Package{}, err
	}
	return finishSoftwarePackageScan(&pkg, softwareType, osType, status, fileFormat), nil
}

func scanSoftwarePackageList(row pg.RowScanner) (domsoftwarepackage.Package, error) {
	var pkg domsoftwarepackage.Package
	var softwareType, osType, status, fileFormat string
	if err := row.Scan(
		&pkg.ID,
		&pkg.Name,
		&softwareType,
		&osType,
		&pkg.Version,
		&status,
		&pkg.IsLatest,
		&pkg.ContentType,
		&fileFormat,
		&pkg.FileSize,
		&pkg.CreatedAt,
		&pkg.UpdatedAt,
		&pkg.DeactivatedAt,
		&pkg.CreatedBy,
		&pkg.UpdatedBy,
		&pkg.DeactivatedBy,
	); err != nil {
		return domsoftwarepackage.Package{}, err
	}
	return finishSoftwarePackageScan(&pkg, softwareType, osType, status, fileFormat), nil
}

func finishSoftwarePackageScan(pkg *domsoftwarepackage.Package, softwareType, osType, status, fileFormat string) domsoftwarepackage.Package {
	pkg.SoftwareType = domsoftwarepackage.SoftwareType(softwareType)
	pkg.OSType = domsoftwarepackage.OSType(osType)
	pkg.Status = domsoftwarepackage.Status(status)
	pkg.FileFormat = domsoftwarepackage.FileFormat(fileFormat)
	pkg.CreatedAt = pkg.CreatedAt.UTC()
	pkg.UpdatedAt = pkg.UpdatedAt.UTC()
	pkg.DeactivatedAt = pg.UTCPtr(pkg.DeactivatedAt)
	return *pkg
}
