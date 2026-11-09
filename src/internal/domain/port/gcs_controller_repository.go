package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/gcscontroller"
)

// GCSControllerRepository stores GCS Controllers with sealed certificate material.
type GCSControllerRepository interface {
	Create(ctx context.Context, controller gcscontroller.Controller, materialEnc []byte, encKeyID string) error
	Update(ctx context.Context, controller gcscontroller.Controller) error
	Get(ctx context.Context, id uuid.UUID) (gcscontroller.Controller, error)
	GetMaterial(ctx context.Context, id uuid.UUID) (controller gcscontroller.Controller, materialEnc []byte, encKeyID string, err error)
	List(ctx context.Context, filter gcscontroller.ListFilter) ([]gcscontroller.Controller, int, error)
	ListAll(ctx context.Context) ([]gcscontroller.Controller, error)
}
