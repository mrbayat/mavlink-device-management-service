package presence

import (
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

// EndpointStatus is the latest known presence state for one endpoint.
// It is not history; one row exists per (endpoint_type, endpoint_id).
type EndpointStatus struct {
	EndpointType         string
	EndpointID           uuid.UUID
	Online               bool
	CurrentSessionID     *uuid.UUID
	RouterInstanceID     *uuid.UUID
	LastConnectedAt      *time.Time
	LastDisconnectedAt   *time.Time
	LastDisconnectReason *string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// Validate checks type, reason, and online/session consistency.
func (s EndpointStatus) Validate() error {
	switch s.EndpointType {
	case TypeDMLink, TypeGCSController:
	default:
		return domain.ErrInvalidPresenceEndpointStatus
	}
	if s.EndpointID == uuid.Nil {
		return domain.ErrInvalidPresenceEndpointStatus
	}
	if s.Online {
		if s.CurrentSessionID == nil || *s.CurrentSessionID == uuid.Nil {
			return domain.ErrInvalidPresenceEndpointStatus
		}
	} else if s.CurrentSessionID != nil {
		return domain.ErrInvalidPresenceEndpointStatus
	}
	if s.LastDisconnectReason != nil {
		switch *s.LastDisconnectReason {
		case ReasonDetach, ReasonSuperseded, ReasonRouterShutdown, ReasonReconciled, ReasonStale:
		default:
			return domain.ErrInvalidPresenceEndpointStatus
		}
	}
	return nil
}
