package port

import (
	"context"

	"mavlink-device-management-service/internal/domain/systemsettings"
)

// SystemSettingsRepository stores the singleton system settings row.
type SystemSettingsRepository interface {
	Get(ctx context.Context) (systemsettings.PublicView, error)
}
