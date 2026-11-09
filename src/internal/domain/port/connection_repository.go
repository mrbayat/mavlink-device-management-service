package port

import (
	"context"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/connection"
)

// ConnectionRepository stores drone / DM Link / GCS Controller links.
type ConnectionRepository interface {
	Create(ctx context.Context, c connection.Connection) error
	Update(ctx context.Context, c connection.Connection) error
	Get(ctx context.Context, id uuid.UUID) (connection.Connection, error)
	List(ctx context.Context, filter connection.ListFilter) ([]connection.ListItem, int, error)
	ListAll(ctx context.Context) ([]connection.Connection, error)
}
