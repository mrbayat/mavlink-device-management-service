package softwarepackage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/port"
	pkg "mavlink-device-management-service/internal/domain/softwarepackage"
)

const maxVersionSearch = 64

// Policy is the upload size limit supplied by configuration.
type Policy struct {
	MaxUploadBytes int64
}

// CreateInput is the operator-supplied package metadata and binary.
type CreateInput struct {
	Name             string
	Description      string
	SoftwareType     string
	OSType           string
	Version          string
	IsLatest         bool
	BinaryData       []byte
	OriginalFilename string
	ContentType      string
}

// ListInput is one page of packages plus optional exact filters.
type ListInput struct {
	Limit        int
	Page         int
	SoftwareType string
	OSType       string
	Version      string
	Status       string
	IsLatest     *bool
}

// Service registers installable Agent and GCS Connector packages.
type Service struct {
	repo   port.SoftwarePackageRepository
	tx     port.Tx
	policy Policy
}

// NewService wires create-package dependencies.
func NewService(repo port.SoftwarePackageRepository, tx port.Tx, policy Policy) (*Service, error) {
	switch {
	case repo == nil:
		return nil, errors.New("software package repository is missing")
	case tx == nil:
		return nil, errors.New("software package tx is missing")
	case policy.MaxUploadBytes < 1:
		return nil, errors.New("max upload bytes must be positive")
	}
	return &Service{repo: repo, tx: tx, policy: policy}, nil
}

// Create hashes the binary, builds an ACTIVE package, and inserts it.
// When IsLatest is true, other packages in the same (software_type, os_type) family are cleared first.
func (s *Service) Create(ctx context.Context, actor uuid.UUID, in CreateInput) (pkg.Package, error) {
	if actor == uuid.Nil {
		return pkg.Package{}, domain.ErrInvalidCreatedBy
	}
	if int64(len(in.BinaryData)) > s.policy.MaxUploadBytes {
		return pkg.Package{}, domain.ErrSoftwarePackageTooLarge
	}
	sum := sha256.Sum256(in.BinaryData)
	got, err := pkg.New(
		in.Name,
		in.Description,
		pkg.SoftwareType(in.SoftwareType),
		pkg.OSType(in.OSType),
		in.Version,
		hex.EncodeToString(sum[:]),
		in.BinaryData,
		in.OriginalFilename,
		in.ContentType,
		int64(len(in.BinaryData)),
		in.IsLatest,
		actor,
	)
	if err != nil {
		return pkg.Package{}, err
	}
	persist := func(ctx context.Context) error {
		if got.IsLatest {
			if err := s.repo.ClearLatest(ctx, got.SoftwareType, got.OSType); err != nil {
				return err
			}
		}
		return s.repo.Create(ctx, got)
	}
	if got.IsLatest {
		err = s.tx.WithTx(ctx, persist)
	} else {
		err = persist(ctx)
	}
	if err != nil {
		return pkg.Package{}, err
	}
	slog.Info("software package created",
		"package_id", got.ID.String(),
		"software_type", string(got.SoftwareType),
		"os_type", string(got.OSType),
		"version", got.Version,
		"is_latest", got.IsLatest,
		"actor_id", actor.String(),
	)
	return got, nil
}

// Get returns one package without the binary payload.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (pkg.Package, error) {
	if id == uuid.Nil {
		return pkg.Package{}, domain.ErrSoftwarePackageNotFound
	}
	return s.repo.Get(ctx, id)
}

// List returns one page ordered newest-first. page is 1-based.
func (s *Service) List(ctx context.Context, in ListInput) ([]pkg.Package, int, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.List(ctx, filter)
}

// Deactivate marks an existing package inactive and stores the result.
func (s *Service) Deactivate(ctx context.Context, actor, id uuid.UUID) (pkg.Package, error) {
	return s.applyStatus(ctx, actor, id, "software package deactivated", (*pkg.Package).Deactivate)
}

// Activate marks an existing package active and stores the result.
func (s *Service) Activate(ctx context.Context, actor, id uuid.UUID) (pkg.Package, error) {
	return s.applyStatus(ctx, actor, id, "software package activated", (*pkg.Package).Activate)
}

func (s *Service) applyStatus(
	ctx context.Context,
	actor, id uuid.UUID,
	logMsg string,
	fn func(*pkg.Package, uuid.UUID) error,
) (pkg.Package, error) {
	if actor == uuid.Nil {
		return pkg.Package{}, domain.ErrInvalidCreatedBy
	}
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return pkg.Package{}, err
	}
	if err := fn(&got, actor); err != nil {
		return pkg.Package{}, err
	}
	if err := s.repo.Update(ctx, got); err != nil {
		return pkg.Package{}, err
	}
	slog.Info(logMsg,
		"package_id", got.ID.String(),
		"actor_id", actor.String(),
	)
	return got, nil
}

// Download returns an ACTIVE package including its binary payload.
func (s *Service) Download(ctx context.Context, id uuid.UUID) (pkg.Package, error) {
	if id == uuid.Nil {
		return pkg.Package{}, domain.ErrSoftwarePackageNotFound
	}
	got, err := s.repo.GetWithBinary(ctx, id)
	if err != nil {
		return pkg.Package{}, err
	}
	if got.Status != pkg.StatusActive {
		return pkg.Package{}, domain.ErrSoftwarePackageInactive
	}
	return got, nil
}

// Delete permanently removes a package from the database.
func (s *Service) Delete(ctx context.Context, actor, id uuid.UUID) error {
	if actor == uuid.Nil {
		return domain.ErrInvalidCreatedBy
	}
	if id == uuid.Nil {
		return domain.ErrSoftwarePackageNotFound
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	slog.Info("software package deleted",
		"package_id", id.String(),
		"actor_id", actor.String(),
	)
	return nil
}

// MaxUploadBytes exposes the configured upload ceiling for the HTTP layer.
func (s *Service) MaxUploadBytes() int64 {
	return s.policy.MaxUploadBytes
}

func listFilter(in ListInput) (pkg.ListFilter, error) {
	softwareType := pkg.SoftwareType(strings.TrimSpace(in.SoftwareType))
	if softwareType != "" && softwareType != pkg.SoftwareTypeDMLink && softwareType != pkg.SoftwareTypeGCSConnector {
		return pkg.ListFilter{}, domain.ErrInvalidSoftwareType
	}
	osType := pkg.OSType(strings.TrimSpace(in.OSType))
	if osType != "" && osType != pkg.OSTypeLinux && osType != pkg.OSTypeWindows {
		return pkg.ListFilter{}, domain.ErrInvalidOSType
	}
	status := pkg.Status(strings.TrimSpace(in.Status))
	if status != "" && status != pkg.StatusActive && status != pkg.StatusInactive {
		return pkg.ListFilter{}, domain.ErrInvalidStatus
	}
	version := strings.TrimSpace(in.Version)
	if n := utf8.RuneCountInString(version); n > maxVersionSearch || strings.ContainsFunc(version, unicode.IsControl) {
		return pkg.ListFilter{}, domain.ErrInvalidSoftwarePackageVersion
	}
	return pkg.ListFilter{
		SoftwareType: softwareType,
		OSType:       osType,
		Version:      version,
		Status:       status,
		IsLatest:     in.IsLatest,
		Limit:        in.Limit,
		Offset:       (in.Page - 1) * in.Limit,
	}, nil
}
