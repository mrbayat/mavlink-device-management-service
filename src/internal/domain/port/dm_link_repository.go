package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/dmlink"
)

// DMLinkRepository stores DM Links with sealed certificate material.
type DMLinkRepository interface {
	Create(ctx context.Context, link dmlink.Link, materialEnc []byte, encKeyID string) error
	Update(ctx context.Context, link dmlink.Link) error
	Get(ctx context.Context, id uuid.UUID) (dmlink.Link, error)
	GetMaterial(ctx context.Context, id uuid.UUID) (link dmlink.Link, materialEnc []byte, encKeyID string, err error)
	List(ctx context.Context, filter dmlink.ListFilter) ([]dmlink.Link, int, error)
	ListAll(ctx context.Context) ([]dmlink.Link, error)
}
