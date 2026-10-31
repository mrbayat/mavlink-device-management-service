package systemsettings

import (
	"context"

	"mavlink-device-management-service/internal/domain/port"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
)

// Service runs system settings use cases.
type Service struct {
	repo port.SystemSettingsRepository
}

// NewService wires the repository supplied by composition.
func NewService(repo port.SystemSettingsRepository) *Service {
	return &Service{repo: repo}
}

// Get returns the non-secret singleton settings fields.
func (s *Service) Get(ctx context.Context) (domsettings.PublicView, error) {
	return s.repo.Get(ctx)
}
