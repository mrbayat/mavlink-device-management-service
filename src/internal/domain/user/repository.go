package user

import (
	"context"

	"github.com/google/uuid"
)

// Repository stores users. Username uniqueness is on the stored (trimmed,
// lowercase) value; INACTIVE does not free it. Insert reports
// domain.ErrUsernameConflict on a duplicate. GetByID and GetByUsername report
// domain.ErrUserNotFound when the row is absent. GetByIDForUpdate locks that
// user row inside the caller's transaction and does not lock refresh rows.
type Repository interface {
	Insert(ctx context.Context, u User) error
	GetByID(ctx context.Context, id uuid.UUID) (User, error)
	GetByUsername(ctx context.Context, username string) (User, error)
	GetByIDForUpdate(ctx context.Context, id uuid.UUID) (User, error)
	Update(ctx context.Context, u User) error
}
