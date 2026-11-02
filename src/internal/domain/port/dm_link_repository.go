package port

import (
	"context"

	"mavlink-device-management-service/internal/domain/dmlink"
)

// DMLinkRepository stores DM Links with sealed certificate material.
type DMLinkRepository interface {
	Create(ctx context.Context, link dmlink.Link, materialEnc []byte, encKeyID string) error
	List(ctx context.Context, filter dmlink.ListFilter) ([]dmlink.Link, error)
}
