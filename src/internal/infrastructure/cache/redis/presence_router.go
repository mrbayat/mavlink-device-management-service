package redis

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// PresenceRouterLiveness checks Router heartbeat keys written by the Router presence service.
type PresenceRouterLiveness struct {
	client      *Client
	keyPrefix   string
}

// NewPresenceRouterLiveness uses the process Redis client and configured key prefix.
func NewPresenceRouterLiveness(c *Client, routerKeyPrefix string) *PresenceRouterLiveness {
	return &PresenceRouterLiveness{
		client:    c,
		keyPrefix: strings.TrimSpace(routerKeyPrefix),
	}
}

// Alive reports whether the configured router presence key exists.
func (l *PresenceRouterLiveness) Alive(ctx context.Context, routerInstanceID uuid.UUID) (bool, error) {
	if l == nil || l.client == nil || l.client.inner == nil {
		return false, fmt.Errorf("presence router liveness: redis unavailable")
	}
	if l.keyPrefix == "" {
		return false, fmt.Errorf("presence router liveness: empty key prefix")
	}
	n, err := l.client.inner.Exists(ctx, l.keyPrefix+routerInstanceID.String()).Result()
	if err != nil {
		return false, fmt.Errorf("presence router liveness: %w", err)
	}
	return n > 0, nil
}
