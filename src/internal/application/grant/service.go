package grant

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/outbox"
	"mavlink-device-management-service/internal/domain/port"
)

// ListInput is one page of grants plus optional search fields.
type ListInput struct {
	Limit    int
	Page     int
	DeviceID string
	GCSID    string
	Status   string
}

// Service runs grant use cases against identity and grant ports.
type Service struct {
	identities port.IdentityRepository
	grants     port.GrantRepository
	tx         port.Tx
	outbox     port.OutboxRepository
	cfg        config.OutboxConfig
}

// NewService wires the repositories and optional outbox writer.
func NewService(identities port.IdentityRepository, grants port.GrantRepository, tx port.Tx, events port.OutboxRepository, cfg config.OutboxConfig) *Service {
	return &Service{identities: identities, grants: grants, tx: tx, outbox: events, cfg: cfg}
}

// Create stores a grant after checking both identities and their roles.
func (s *Service) Create(ctx context.Context, actor uuid.UUID, deviceIDRaw, gcsIDRaw string) (grant.Grant, error) {
	deviceID, err := parseUUID(deviceIDRaw)
	if err != nil {
		return grant.Grant{}, err
	}
	gcsID, err := parseUUID(gcsIDRaw)
	if err != nil {
		return grant.Grant{}, err
	}
	dev, err := s.requireRole(ctx, deviceID, identity.RoleDevice)
	if err != nil {
		return grant.Grant{}, err
	}
	gcs, err := s.requireRole(ctx, gcsID, identity.RoleGCS)
	if err != nil {
		return grant.Grant{}, err
	}
	g, err := grant.New(deviceID, gcsID, actor)
	if err != nil {
		return grant.Grant{}, err
	}
	if err := s.write(ctx, func(ctx context.Context) error {
		return s.grants.Create(ctx, g)
	}, outbox.GrantCreated, actor, g); err != nil {
		return grant.Grant{}, err
	}
	g.DeviceName = dev.DisplayName
	g.GCSName = gcs.DisplayName
	return g, nil
}

func (s *Service) requireRole(ctx context.Context, id uuid.UUID, role identity.Role) (identity.Identity, error) {
	got, err := s.identities.Get(ctx, id)
	if err != nil {
		return identity.Identity{}, err
	}
	if got.Role != role {
		return identity.Identity{}, domain.ErrInvalidRole
	}
	return got, nil
}

// Get returns one grant by id.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (grant.Grant, error) {
	return s.grants.Get(ctx, id)
}

// List returns one page of grants. page is 1-based.
func (s *Service) List(ctx context.Context, in ListInput) ([]grant.Grant, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, err
	}
	return s.grants.List(ctx, filter)
}

func listFilter(in ListInput) (grant.ListFilter, error) {
	deviceID, err := optionalUUID(in.DeviceID)
	if err != nil {
		return grant.ListFilter{}, err
	}
	gcsID, err := optionalUUID(in.GCSID)
	if err != nil {
		return grant.ListFilter{}, err
	}
	status := grant.Status(strings.TrimSpace(in.Status))
	if status != "" && status != grant.StatusActive && status != grant.StatusInactive {
		return grant.ListFilter{}, domain.ErrInvalidStatus
	}
	return grant.ListFilter{
		DeviceID: deviceID,
		GCSID:    gcsID,
		Status:   status,
		Limit:    in.Limit,
		Offset:   (in.Page - 1) * in.Limit,
	}, nil
}

func parseUUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, domain.ErrInvalidGrantEndpoints
	}
	return id, nil
}

func optionalUUID(raw string) (uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return uuid.Nil, nil
	}
	return parseUUID(raw)
}

// Deactivate marks an existing grant inactive and stores the result.
func (s *Service) Deactivate(ctx context.Context, actor, id uuid.UUID) (grant.Grant, error) {
	return s.apply(ctx, actor, id, outbox.GrantDeactivated, func(got *grant.Grant) error {
		return got.Deactivate(actor)
	})
}

// Activate marks an existing grant active and stores the result.
func (s *Service) Activate(ctx context.Context, actor, id uuid.UUID) (grant.Grant, error) {
	return s.apply(ctx, actor, id, outbox.GrantActivated, func(got *grant.Grant) error {
		return got.Activate(actor)
	})
}

func (s *Service) apply(ctx context.Context, actor, id uuid.UUID, eventType string, fn func(*grant.Grant) error) (grant.Grant, error) {
	got, err := s.grants.Get(ctx, id)
	if err != nil {
		return grant.Grant{}, err
	}
	if err := fn(&got); err != nil {
		return grant.Grant{}, err
	}
	if err := s.write(ctx, func(ctx context.Context) error {
		return s.grants.Update(ctx, got)
	}, eventType, actor, got); err != nil {
		return grant.Grant{}, err
	}
	return s.grants.Get(ctx, id)
}

func (s *Service) write(ctx context.Context, mutate func(context.Context) error, eventType string, actor uuid.UUID, g grant.Grant) error {
	fn := func(ctx context.Context) error {
		if err := mutate(ctx); err != nil {
			return err
		}
		if !s.cfg.Enabled || s.outbox == nil {
			return nil
		}
		ev, err := outbox.FromGrant(eventType, s.cfg.EventVersion, g, actor)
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
