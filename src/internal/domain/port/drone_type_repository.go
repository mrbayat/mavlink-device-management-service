package port

import (
	"context"

	"mavlink-device-management-service/internal/domain/dronetype"
)

// DroneTypeRepository loads drone type catalog rows.
type DroneTypeRepository interface {
	List(ctx context.Context) ([]dronetype.DroneType, error)
	Exists(ctx context.Context, name string) (bool, error)
}
