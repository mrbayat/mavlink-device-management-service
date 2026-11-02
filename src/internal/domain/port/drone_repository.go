package port

import (
	"context"

	"mavlink-device-management-service/internal/domain/drone"
)

// DroneRepository stores drones.
type DroneRepository interface {
	Create(ctx context.Context, d drone.Drone) error
}
