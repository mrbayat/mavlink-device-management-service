package connection

import (
	"strings"

	"mavlink-device-management-service/internal/domain"
)

// PresenceStatus summarizes DM Link + GCS Controller online state for one connection.
type PresenceStatus string

const (
	PresenceStatusOnline  PresenceStatus = "online"
	PresenceStatusOffline PresenceStatus = "offline"
	PresenceStatusPartial PresenceStatus = "partial"
)

// DerivePresenceStatus maps two endpoint online flags (missing row → false).
func DerivePresenceStatus(dmOnline, gcsOnline bool) PresenceStatus {
	switch {
	case dmOnline && gcsOnline:
		return PresenceStatusOnline
	case !dmOnline && !gcsOnline:
		return PresenceStatusOffline
	default:
		return PresenceStatusPartial
	}
}

// ParsePresenceStatus validates a list filter value.
func ParsePresenceStatus(raw string) (PresenceStatus, error) {
	s := PresenceStatus(strings.TrimSpace(strings.ToLower(raw)))
	switch s {
	case PresenceStatusOnline, PresenceStatusOffline, PresenceStatusPartial:
		return s, nil
	default:
		return "", domain.ErrInvalidPresenceStatus
	}
}
