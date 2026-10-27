package identity

import (
	"context"

	"github.com/google/uuid"

	ident "mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/port"
)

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
func (s *Service) List(ctx context.Context, limit, page int) ([]ident.Identity, error) {
	skip := (page - 1) * limit
	return s.repo.List(ctx, limit, skip)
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
