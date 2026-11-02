package port

import "context"

// IdentifierCounterRepository allocates monotonic identifier ids per scope.
type IdentifierCounterRepository interface {
	Next(ctx context.Context, counterType string) (int64, error)
}
