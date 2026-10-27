package policy

import (
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending   = "pending"
	StatusPublished = "published"
	StatusFailed    = "failed"
	AggregateType   = "router_policy"
)

// Publication is one stored router policy revision. published_by stays nil.
type Publication struct {
	ID          uuid.UUID
	Revision    int64
	Description string
	PublishedBy *uuid.UUID
	PublishedAt time.Time
	Message     Message
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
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
