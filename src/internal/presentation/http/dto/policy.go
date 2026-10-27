package dto

import "mavlink-device-management-service/internal/domain/policy"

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

// FromPublication maps a stored publication to the HTTP body.
func FromPublication(p policy.Publication) RouterPublicationResponse {
	return RouterPublicationResponse{
		ID:          p.ID.String(),
		Revision:    p.Revision,
		Status:      p.Status,
		PublishedAt: rfc3339UTC(p.PublishedAt),
	}
}
