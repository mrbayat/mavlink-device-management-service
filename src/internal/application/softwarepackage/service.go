package softwarepackage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/port"
	pkg "mavlink-device-management-service/internal/domain/softwarepackage"
)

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
	BinaryData       []byte
	OriginalFilename string
	ContentType      string
}

// Service registers installable Agent and GCS Connector packages.
type Service struct {
	repo   port.SoftwarePackageRepository
	policy Policy
}

// NewService wires create-package dependencies.
func NewService(repo port.SoftwarePackageRepository, policy Policy) (*Service, error) {
	switch {
	case repo == nil:
		return nil, errors.New("software package repository is missing")
	case policy.MaxUploadBytes < 1:
		return nil, errors.New("max upload bytes must be positive")
	}
	return &Service{repo: repo, policy: policy}, nil
}

// Create hashes the binary, builds an ACTIVE package, and inserts it.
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
		actor,
	)
	if err != nil {
		return pkg.Package{}, err
	}
	if err := s.repo.Create(ctx, got); err != nil {
		return pkg.Package{}, err
	}
	slog.Info("software package created",
		"package_id", got.ID.String(),
		"software_type", string(got.SoftwareType),
		"os_type", string(got.OSType),
		"version", got.Version,
		"actor_id", actor.String(),
	)
	return got, nil
}

// MaxUploadBytes exposes the configured upload ceiling for the HTTP layer.
func (s *Service) MaxUploadBytes() int64 {
	return s.policy.MaxUploadBytes
}
