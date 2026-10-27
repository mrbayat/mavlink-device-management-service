package policy

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending   = "pending"
	StatusPublished = "published"
	StatusFailed    = "failed"
	AggregateType   = "router_policy"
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
	Description  string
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

// NewPublication builds a pending row. published_by is left empty.
func NewPublication(revision int64, description string, at time.Time, snap Snapshot) (Publication, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Publication{}, err
	}
	at = at.UTC()
	return Publication{
		ID:          id,
		Revision:    revision,
		Description: description,
		PublishedAt: at,
		Message: Message{
			EventType:   EventPublished,
			Revision:    revision,
			PublishedAt: at.Format(time.RFC3339),
			Identities:  snap.Identities,
			Grants:      snap.Grants,
		},
		Status:    StatusPending,
		CreatedAt: at,
		UpdatedAt: at,
	}, nil
}
