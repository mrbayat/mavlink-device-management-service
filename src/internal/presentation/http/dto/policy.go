package dto

import (
	"encoding/json"

	"mavlink-device-management-service/internal/domain/policy"
)

// PublishRouterRequest is the publish body. Extra fields are rejected by binding.
type PublishRouterRequest struct {
	Description string `json:"description"`
}

// RouterPublicationResponse is the 202 body for one publication.
type RouterPublicationResponse struct {
	ID          string `json:"id"`
	Revision    int64  `json:"revision"`
	Status      string `json:"status"`
	PublishedAt string `json:"published_at"`
}

// RouterPublicationItemResponse is one publication on a list page. It has no snapshot.
type RouterPublicationItemResponse struct {
	ID          string  `json:"id"`
	Revision    int64   `json:"revision"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	PublishedBy *string `json:"published_by"`
	PublishedAt string  `json:"published_at"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// RouterPublicationListResponse is a page of publications.
type RouterPublicationListResponse struct {
	Items []RouterPublicationItemResponse `json:"items"`
	Limit int                             `json:"limit"`
	Page  int                             `json:"page"`
}

// RouterPublicationDetailResponse is one publication including the stored snapshot JSON.
type RouterPublicationDetailResponse struct {
	RouterPublicationItemResponse
	Snapshot json.RawMessage `json:"snapshot"`
}

// FromPublication maps a stored publication to the HTTP body.
func FromPublication(p policy.Publication) RouterPublicationResponse {
	return RouterPublicationResponse{
		ID:          p.ID.String(),
		Revision:    p.Revision,
		Status:      p.Status,
		PublishedAt: rfc3339UTC(p.PublishedAt),
	}
}

// FromPublicationItem maps a stored publication to a list item.
func FromPublicationItem(p policy.Publication) RouterPublicationItemResponse {
	return RouterPublicationItemResponse{
		ID:          p.ID.String(),
		Revision:    p.Revision,
		Description: p.Description,
		Status:      p.Status,
		PublishedBy: uuidStringPtr(p.PublishedBy),
		PublishedAt: rfc3339UTC(p.PublishedAt),
		CreatedAt:   rfc3339UTC(p.CreatedAt),
		UpdatedAt:   rfc3339UTC(p.UpdatedAt),
	}
}

// FromPublicationItems maps a page of publications to HTTP items.
func FromPublicationItems(items []policy.Publication) []RouterPublicationItemResponse {
	out := make([]RouterPublicationItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromPublicationItem(item))
	}
	return out
}

// FromPublicationDetail maps a stored publication including the snapshot bytes as-is.
func FromPublicationDetail(p policy.Publication) RouterPublicationDetailResponse {
	return RouterPublicationDetailResponse{
		RouterPublicationItemResponse: FromPublicationItem(p),
		Snapshot:                      p.SnapshotJSON,
	}
}
