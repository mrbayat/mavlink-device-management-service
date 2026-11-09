package drone

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	"mavlink-device-management-service/internal/domain/port"
)

// ListInput is one page of drones plus optional search fields.
type ListInput struct {
	Limit       int
	Page        int
	Type        string
	Status      string
	DisplayName string
}

// Service runs drone use cases.
type Service struct {
	repo  port.DroneRepository
	types port.DroneTypeRepository
}

// NewService wires the repositories supplied by composition.
func NewService(repo port.DroneRepository, types port.DroneTypeRepository) *Service {
	return &Service{repo: repo, types: types}
}

// Create builds an active drone after validating the drone type exists.
func (s *Service) Create(ctx context.Context, actor uuid.UUID, displayName, typeName, description string) (domdrone.Drone, error) {
	d, err := domdrone.New(displayName, typeName, description, actor)
	if err != nil {
		return domdrone.Drone{}, err
	}
	if err := s.requireType(ctx, d.Type); err != nil {
		return domdrone.Drone{}, err
	}
	if err := s.repo.Create(ctx, d); err != nil {
		return domdrone.Drone{}, err
	}
	return d, nil
}

// Get returns one drone by id, or ErrDroneNotFound.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (domdrone.Drone, error) {
	return s.repo.Get(ctx, id)
}

// List returns one page of drones. page is 1-based; the repository still uses a row skip.
func (s *Service) List(ctx context.Context, in ListInput) ([]domdrone.Drone, int, error) {
	filter, err := listFilter(in)
	if err != nil {
		return nil, 0, err
	}
	if filter.Type != "" {
		if err := s.requireType(ctx, filter.Type); err != nil {
			return nil, 0, err
		}
	}
	return s.repo.List(ctx, filter)
}

// Update replaces display_name, type, and description after validating the drone type exists.
func (s *Service) Update(ctx context.Context, actor, id uuid.UUID, displayName, typeName, description string) (domdrone.Drone, error) {
	return s.apply(ctx, id, func(got *domdrone.Drone) error {
		if err := got.Update(actor, displayName, typeName, description); err != nil {
			return err
		}
		return s.requireType(ctx, got.Type)
	})
}

// Deactivate marks an existing drone inactive and stores the result.
func (s *Service) Deactivate(ctx context.Context, actor, id uuid.UUID) (domdrone.Drone, error) {
	return s.apply(ctx, id, func(got *domdrone.Drone) error {
		return got.Deactivate(actor)
	})
}

// Activate marks an existing drone active and stores the result.
func (s *Service) Activate(ctx context.Context, actor, id uuid.UUID) (domdrone.Drone, error) {
	return s.apply(ctx, id, func(got *domdrone.Drone) error {
		return got.Activate(actor)
	})
}

// Delete soft-deletes an existing drone.
func (s *Service) Delete(ctx context.Context, actor, id uuid.UUID) error {
	_, err := s.apply(ctx, id, func(got *domdrone.Drone) error {
		return got.Delete(actor)
	})
	return err
}

func (s *Service) apply(ctx context.Context, id uuid.UUID, fn func(*domdrone.Drone) error) (domdrone.Drone, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return domdrone.Drone{}, err
	}
	if err := fn(&got); err != nil {
		return domdrone.Drone{}, err
	}
	if err := s.repo.Update(ctx, got); err != nil {
		return domdrone.Drone{}, err
	}
	return got, nil
}

func (s *Service) requireType(ctx context.Context, typeName string) error {
	ok, err := s.types.Exists(ctx, typeName)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrInvalidDroneType
	}
	return nil
}

func listFilter(in ListInput) (domdrone.ListFilter, error) {
	status := domdrone.Status(strings.TrimSpace(in.Status))
	if status != "" && status != domdrone.StatusActive && status != domdrone.StatusInactive {
		return domdrone.ListFilter{}, domain.ErrInvalidStatus
	}
	return domdrone.ListFilter{
		Type:        strings.TrimSpace(in.Type),
		Status:      status,
		DisplayName: strings.TrimSpace(in.DisplayName),
		Limit:       in.Limit,
		Offset:      (in.Page - 1) * in.Limit,
	}, nil
}
