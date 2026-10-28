package dto

import (
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/identity"
)

// CreateIdentityRequest is the create body. Extra fields are rejected by binding.
type CreateIdentityRequest struct {
	Role        string `json:"role"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
}

// SetFingerprintRequest is the set-fingerprint body.
type SetFingerprintRequest struct {
	Fingerprint string `json:"fingerprint"`
}

// IdentityResponse is one identity on the wire.
type IdentityResponse struct {
	ID            string  `json:"id"`
	Role          string  `json:"role"`
	Fingerprint   *string `json:"fingerprint"`
	Status        string  `json:"status"`
	DisplayName   string  `json:"display_name"`
	Description   string  `json:"description"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
	DeactivatedAt *string `json:"deactivated_at"`
	CreatedBy     string  `json:"created_by"`
	UpdatedBy     string  `json:"updated_by"`
	DeactivatedBy *string `json:"deactivated_by"`
}

// IdentityListResponse is a page of identities.
type IdentityListResponse struct {
	Items []IdentityResponse `json:"items"`
	Limit int                `json:"limit"`
	Page  int                `json:"page"`
}

// FromIdentity maps a domain identity to the HTTP body.
func FromIdentity(id identity.Identity) IdentityResponse {
	return IdentityResponse{
		ID:            id.ID.String(),
		Role:          string(id.Role),
		Fingerprint:   fingerprintPtr(id.Fingerprint),
		Status:        string(id.Status),
		DisplayName:   id.DisplayName,
		Description:   id.Description,
		CreatedAt:     rfc3339UTC(id.CreatedAt),
		UpdatedAt:     rfc3339UTC(id.UpdatedAt),
		DeactivatedAt: rfc3339UTCPtr(id.DeactivatedAt),
		CreatedBy:     id.CreatedBy.String(),
		UpdatedBy:     id.UpdatedBy.String(),
		DeactivatedBy: uuidStringPtr(id.DeactivatedBy),
	}
}

// FromIdentities maps a page of identities to HTTP items.
func FromIdentities(items []identity.Identity) []IdentityResponse {
	out := make([]IdentityResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromIdentity(item))
	}
	return out
}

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

func fingerprintPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func uuidStringPtr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}
