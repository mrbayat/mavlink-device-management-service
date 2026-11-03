package connection

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	domconnection "mavlink-device-management-service/internal/domain/connection"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	"mavlink-device-management-service/internal/domain/port"
)

// Service runs connection use cases.
type Service struct {
	repo           port.ConnectionRepository
	drones         port.DroneRepository
	dmLinks        port.DMLinkRepository
	gcsControllers port.GCSControllerRepository
}

// NewService wires the repositories supplied by composition.
func NewService(
	repo port.ConnectionRepository,
	drones port.DroneRepository,
	dmLinks port.DMLinkRepository,
	gcsControllers port.GCSControllerRepository,
) *Service {
	return &Service{
		repo:           repo,
		drones:         drones,
		dmLinks:        dmLinks,
		gcsControllers: gcsControllers,
	}
}

// Create stores an active connection after validating endpoint refs are present and ACTIVE.
func (s *Service) Create(
	ctx context.Context,
	actor uuid.UUID,
	description, droneIDRaw, dmLinkIDRaw, gcsControllerIDRaw string,
) (domconnection.Connection, error) {
	droneID, err := parseUUID(droneIDRaw)
	if err != nil {
		return domconnection.Connection{}, err
	}
	dmLinkID, err := parseUUID(dmLinkIDRaw)
	if err != nil {
		return domconnection.Connection{}, err
	}
	gcsControllerID, err := parseUUID(gcsControllerIDRaw)
	if err != nil {
		return domconnection.Connection{}, err
	}
	if err := s.requireActiveEndpoints(ctx, droneID, dmLinkID, gcsControllerID); err != nil {
		return domconnection.Connection{}, err
	}
	got, err := domconnection.New(uuid.Nil, description, droneID, dmLinkID, gcsControllerID, actor)
	if err != nil {
		return domconnection.Connection{}, err
	}
	if err := s.repo.Create(ctx, got); err != nil {
		return domconnection.Connection{}, err
	}
	return got, nil
}

// ListInput is one page of connections.
type ListInput struct {
	Limit int
	Page  int
}

// List returns one page of connections with endpoint display fields.
func (s *Service) List(ctx context.Context, in ListInput) ([]domconnection.ListItem, error) {
	return s.repo.List(ctx, domconnection.ListFilter{
		Limit:  in.Limit,
		Offset: (in.Page - 1) * in.Limit,
	})
}

// Get returns one connection by id without joining endpoint rows, or ErrConnectionNotFound.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (domconnection.Connection, error) {
	return s.repo.Get(ctx, id)
}

// Deactivate marks an existing connection inactive and stores the result.
func (s *Service) Deactivate(ctx context.Context, actor, id uuid.UUID) (domconnection.Connection, error) {
	return s.apply(ctx, id, func(got *domconnection.Connection) error {
		return got.Deactivate(actor)
	})
}

// Activate marks an existing connection active and stores the result.
func (s *Service) Activate(ctx context.Context, actor, id uuid.UUID) (domconnection.Connection, error) {
	return s.apply(ctx, id, func(got *domconnection.Connection) error {
		return got.Activate(actor)
	})
}

func (s *Service) apply(ctx context.Context, id uuid.UUID, fn func(*domconnection.Connection) error) (domconnection.Connection, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return domconnection.Connection{}, err
	}
	if err := fn(&got); err != nil {
		return domconnection.Connection{}, err
	}
	if err := s.repo.Update(ctx, got); err != nil {
		return domconnection.Connection{}, err
	}
	return got, nil
}

func (s *Service) requireActiveEndpoints(ctx context.Context, droneID, dmLinkID, gcsControllerID uuid.UUID) error {
	if err := s.requireActiveDrone(ctx, droneID); err != nil {
		return err
	}
	if err := s.requireActiveDMLink(ctx, dmLinkID); err != nil {
		return err
	}
	return s.requireActiveGCSController(ctx, gcsControllerID)
}

func (s *Service) requireActiveDrone(ctx context.Context, id uuid.UUID) error {
	got, err := s.drones.Get(ctx, id)
	if err != nil {
		return err
	}
	if got.Status != domdrone.StatusActive {
		return domain.ErrInvalidConnection
	}
	return nil
}

func (s *Service) requireActiveDMLink(ctx context.Context, id uuid.UUID) error {
	got, err := s.dmLinks.Get(ctx, id)
	if err != nil {
		return err
	}
	if got.Status != domdmlink.StatusActive {
		return domain.ErrInvalidConnection
	}
	return nil
}

func (s *Service) requireActiveGCSController(ctx context.Context, id uuid.UUID) error {
	got, err := s.gcsControllers.Get(ctx, id)
	if err != nil {
		return err
	}
	if got.Status != domgcscontroller.StatusActive {
		return domain.ErrInvalidConnection
	}
	return nil
}

func parseUUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, domain.ErrInvalidConnection
	}
	return id, nil
}
