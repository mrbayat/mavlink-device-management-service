package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/policy"
)

// PolicyRepository stores router policy revisions on the current executor.
type PolicyRepository interface {
	Create(ctx context.Context, p policy.Publication) error
	Get(ctx context.Context, id uuid.UUID) (policy.Publication, error)
	List(ctx context.Context, filter policy.ListFilter) ([]policy.Publication, int, error)
	MarkStatus(ctx context.Context, id uuid.UUID, status string) error
}
