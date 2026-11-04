package policy

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

const (
	StatusPending   = "pending"
	StatusPublished = "published"
	StatusFailed    = "failed"
	AggregateType   = "router_policy"
	// CounterType is the identifier_counters.type for policy revision numbers.
	CounterType = "ROUTER_POLICY"
)

// ListFilter is the repository page and optional search.
type ListFilter struct {
	Revision int64
	Status   string
	Limit    int
	Offset   int
}

// Publication is one stored router policy revision. PublishedBy is optional.
type Publication struct {
	ID           uuid.UUID
	Revision     int64
	PublishedBy  *uuid.UUID
	PublishedAt  time.Time
	Message      Message
	SnapshotJSON json.RawMessage
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// ValidStatus reports whether s is pending, published, or failed.
func ValidStatus(s string) bool {
	switch s {
	case StatusPending, StatusPublished, StatusFailed:
		return true
	}
	return false
}

// NewPublication builds a pending row with the operator who published it.
func NewPublication(revision int64, at time.Time, snap Snapshot, publishedBy uuid.UUID) (Publication, error) {
	if publishedBy == uuid.Nil {
		return Publication{}, domain.ErrInvalidCreatedBy
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Publication{}, err
	}
	at = at.UTC()
	return Publication{
		ID:          id,
		Revision:    revision,
		PublishedBy: &publishedBy,
		PublishedAt: at,
		Message: Message{
			EventType:    EventPublished,
			Revision:     revision,
			PublishedAt:  at.Format(time.RFC3339),
			RouterConfig: snap.RouterConfig,
		},
		Status:    StatusPending,
		CreatedAt: at,
		UpdatedAt: at,
	}, nil
}
