package port

import (
	"context"

	"mavlink-device-management-service/internal/domain/drone"
)

// DroneRepository stores drones.
type DroneRepository interface {
	Create(ctx context.Context, d drone.Drone) error
	List(ctx context.Context, filter drone.ListFilter) ([]drone.Drone, error)
}
