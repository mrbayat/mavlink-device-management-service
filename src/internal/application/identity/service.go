package identity

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	ident "mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/port"
)

// ListInput is one page of identities plus optional search fields.
type ListInput struct {
	Limit       int
	Page        int
	Role        string
	Status      string
	DisplayName string
}

// Service runs identity use cases against the phase-11 repository port.
type Service struct {
	repo port.IdentityRepository
}

// NewService wires the repository supplied by composition.
func NewService(repo port.IdentityRepository) *Service {
	return &Service{repo: repo}
}

// Create builds an active identity and stores it.
func (s *Service) Create(ctx context.Context, role ident.Role, fingerprint, displayName, description string) (ident.Identity, error) {
	id, err := ident.New(role, fingerprint, displayName, description)
	if err != nil {
		return ident.Identity{}, err
	}
	if err := s.repo.Create(ctx, id); err != nil {
		return ident.Identity{}, err
	}
	return id, nil
}

// Get returns one identity by id.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (ident.Identity, error) {
	return s.repo.Get(ctx, id)
}

// List returns one page of identities. page is 1-based; the repository still uses a row skip.
func (s *Service) List(ctx context.Context, in ListInput) ([]ident.Identity, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, filter)
}

func listFilter(in ListInput) (ident.ListFilter, error) {
	role := ident.Role(strings.TrimSpace(in.Role))
	if role != "" && role != ident.RoleDevice && role != ident.RoleGCS {
		return ident.ListFilter{}, domain.ErrInvalidRole
	}
	status := ident.Status(strings.TrimSpace(in.Status))
	if status != "" && status != ident.StatusActive && status != ident.StatusInactive {
		return ident.ListFilter{}, domain.ErrInvalidStatus
	}
	return ident.ListFilter{
		Role:        role,
		Status:      status,
		DisplayName: strings.TrimSpace(in.DisplayName),
		Limit:       in.Limit,
		Offset:      (in.Page - 1) * in.Limit,
	}, nil
}

// Deactivate marks an existing identity inactive and stores the result.
func (s *Service) Deactivate(ctx context.Context, id uuid.UUID) (ident.Identity, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return ident.Identity{}, err
	}
	if err := got.Deactivate(); err != nil {
		return ident.Identity{}, err
	}
	if err := s.repo.Update(ctx, got); err != nil {
		return ident.Identity{}, err
	}
	return got, nil
}

// Activate marks an existing identity active and stores the result.
func (s *Service) Activate(ctx context.Context, id uuid.UUID) (ident.Identity, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return ident.Identity{}, err
	}
	if err := got.Activate(); err != nil {
		return ident.Identity{}, err
	}
	if err := s.repo.Update(ctx, got); err != nil {
		return ident.Identity{}, err
	}
	return got, nil
}
