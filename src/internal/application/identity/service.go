package identity

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	ident "mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/outbox"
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
	repo   port.IdentityRepository
	grants port.GrantRepository
	tx     port.Tx
	outbox port.OutboxRepository
	cfg    config.OutboxConfig
}

// NewService wires the repositories and optional outbox supplied by composition.
func NewService(repo port.IdentityRepository, grants port.GrantRepository, tx port.Tx, events port.OutboxRepository, cfg config.OutboxConfig) *Service {
	return &Service{repo: repo, grants: grants, tx: tx, outbox: events, cfg: cfg}
}

// Create builds an active identity without a fingerprint and stores it.
func (s *Service) Create(ctx context.Context, actor uuid.UUID, role ident.Role, displayName, description string) (ident.Identity, error) {
	id, err := ident.New(role, displayName, description, actor)
	if err != nil {
		return ident.Identity{}, err
	}
	if err := s.write(ctx, func(ctx context.Context) error {
		return s.repo.Create(ctx, id)
	}, outbox.IdentityCreated, actor, id); err != nil {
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
func (s *Service) Deactivate(ctx context.Context, actor, id uuid.UUID) (ident.Identity, error) {
	return s.apply(ctx, actor, id, outbox.IdentityDeactivated, func(got *ident.Identity) error {
		return got.Deactivate(actor)
	})
}

// Activate marks an existing identity active and stores the result.
func (s *Service) Activate(ctx context.Context, actor, id uuid.UUID) (ident.Identity, error) {
	return s.apply(ctx, actor, id, outbox.IdentityActivated, func(got *ident.Identity) error {
		return got.Activate(actor)
	})
}

// SetFingerprint stores or replaces the identity fingerprint.
func (s *Service) SetFingerprint(ctx context.Context, actor, id uuid.UUID, fingerprint string) (ident.Identity, error) {
	return s.apply(ctx, actor, id, outbox.IdentityFingerprintSet, func(got *ident.Identity) error {
		return got.SetFingerprint(actor, fingerprint)
	})
}

// Delete permanently removes an identity when no grant references it.
func (s *Service) Delete(ctx context.Context, actor, id uuid.UUID) error {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.write(ctx, func(ctx context.Context) error {
		exists, err := s.grants.ExistsByIdentity(ctx, id)
		if err != nil {
			return err
		}
		if exists {
			return domain.ErrIdentityHasGrants
		}
		return s.repo.Delete(ctx, id)
	}, outbox.IdentityDeleted, actor, got)
}

func (s *Service) apply(ctx context.Context, actor, id uuid.UUID, eventType string, fn func(*ident.Identity) error) (ident.Identity, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return ident.Identity{}, err
	}
	if err := fn(&got); err != nil {
		return ident.Identity{}, err
	}
	if err := s.write(ctx, func(ctx context.Context) error {
		return s.repo.Update(ctx, got)
	}, eventType, actor, got); err != nil {
		return ident.Identity{}, err
	}
	return got, nil
}

func (s *Service) write(ctx context.Context, mutate func(context.Context) error, eventType string, actor uuid.UUID, id ident.Identity) error {
	fn := func(ctx context.Context) error {
		if err := mutate(ctx); err != nil {
			return err
		}
		if !s.cfg.Enabled || s.outbox == nil {
			return nil
		}
		ev, err := outbox.FromIdentity(eventType, s.cfg.EventVersion, id, actor)
		if err != nil {
			return err
		}
		return s.outbox.Save(ctx, ev)
	}
	if s.cfg.Enabled && s.tx != nil {
		return s.tx.WithTx(ctx, fn)
	}
	return fn(ctx)
}
