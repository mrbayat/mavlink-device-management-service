package dto

import (
	"time"

	"github.com/google/uuid"
)

func rfc3339UTC(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func rfc3339UTCPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := rfc3339UTC(*t)
	return &s
}

func uuidStringPtr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}
