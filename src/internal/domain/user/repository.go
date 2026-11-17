package user

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ListFilter is one page of operators plus optional exact and substring search.
type ListFilter struct {
	Role     Role
	Status   Status
	Username string
	Fullname string
	Online   *bool
	Limit    int
	Offset   int
}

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
	List(ctx context.Context, filter ListFilter) ([]User, int, error)
	// TouchLastActivity sets last_activity_at without changing other user fields.
	TouchLastActivity(ctx context.Context, id uuid.UUID, at time.Time) error
	// TouchLastLogout sets last_logout without changing other user fields.
	TouchLastLogout(ctx context.Context, id uuid.UUID, at time.Time) error
	// SetPresence mirrors a 0↔1 socket transition: online flag + last_activity_at in one write.
	SetPresence(ctx context.Context, id uuid.UUID, online bool, at time.Time) error
}
