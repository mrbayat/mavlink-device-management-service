package dronetype

import (
	"context"

	"mavlink-device-management-service/internal/domain/dronetype"
	"mavlink-device-management-service/internal/domain/port"
)

// Service runs drone type catalog use cases.
type Service struct {
	repo port.DroneTypeRepository
}

// NewService wires the repository supplied by composition.
func NewService(repo port.DroneTypeRepository) *Service {
	return &Service{repo: repo}
}

// List returns all drone types ordered by name.
func (s *Service) List(ctx context.Context) ([]dronetype.DroneType, error) {
	return s.repo.List(ctx)
}
