package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/drone"
)

// DroneRepository stores drones.
type DroneRepository interface {
	Create(ctx context.Context, d drone.Drone) error
	Update(ctx context.Context, d drone.Drone) error
	Get(ctx context.Context, id uuid.UUID) (drone.Drone, error)
	List(ctx context.Context, filter drone.ListFilter) ([]drone.Drone, int, error)
}
