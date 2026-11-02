package drone

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	"mavlink-device-management-service/internal/domain/port"
)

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
	ok, err := s.types.Exists(ctx, d.Type)
	if err != nil {
		return domdrone.Drone{}, err
	}
	if !ok {
		return domdrone.Drone{}, domain.ErrInvalidDroneType
	}
	if err := s.repo.Create(ctx, d); err != nil {
		return domdrone.Drone{}, err
	}
	return d, nil
}
