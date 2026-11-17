package presence

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/port"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

const (
	DeviceStatusConnected    = "connected"
	DeviceStatusDisconnected = "disconnected"
)

// DeviceConnectionNotice is the application-level payload for socket broadcast.
type DeviceConnectionNotice struct {
	DeviceType   string
	Status       string
	ID           uuid.UUID
	DisplayName  string
	IdentifierID int64
}

// DeviceConnectionBroadcaster pushes device online/offline to authenticated sockets.
// Implementations must be nil-safe when unset (socket disabled).
type DeviceConnectionBroadcaster interface {
	NotifyDeviceConnection(ctx context.Context, notice DeviceConnectionNotice) error
}

type deviceNotifier struct {
	dmLinks     port.DMLinkRepository
	gcs         port.GCSControllerRepository
	broadcaster DeviceConnectionBroadcaster
}

func (n *deviceNotifier) setBroadcaster(b DeviceConnectionBroadcaster) {
	if n == nil {
		return
	}
	n.broadcaster = b
}

func (n *deviceNotifier) notify(ctx context.Context, endpointType string, endpointID uuid.UUID, status string) {
	if n == nil || n.broadcaster == nil || endpointID == uuid.Nil {
		return
	}
	displayName, identifierID, ok := n.resolve(ctx, endpointType, endpointID)
	if !ok {
		return
	}
	err := n.broadcaster.NotifyDeviceConnection(ctx, DeviceConnectionNotice{
		DeviceType:   endpointType,
		Status:       status,
		ID:           endpointID,
		DisplayName:  displayName,
		IdentifierID: identifierID,
	})
	if err != nil {
		slog.Warn("device connection broadcast failed",
			"device_type", endpointType,
			"status", status,
			"id", endpointID.String(),
			"err", err,
		)
	}
}

func (n *deviceNotifier) resolve(ctx context.Context, endpointType string, endpointID uuid.UUID) (string, int64, bool) {
	switch endpointType {
	case dompresence.TypeDMLink:
		if n.dmLinks == nil {
			return "", 0, false
		}
		link, err := n.dmLinks.Get(ctx, endpointID)
		if err != nil {
			return resolveFail(endpointType, endpointID, err, domain.ErrDMLinkNotFound)
		}
		return link.DisplayName, link.IdentifierID, true
	case dompresence.TypeGCSController:
		if n.gcs == nil {
			return "", 0, false
		}
		ctrl, err := n.gcs.Get(ctx, endpointID)
		if err != nil {
			return resolveFail(endpointType, endpointID, err, domain.ErrGCSControllerNotFound)
		}
		return ctrl.DisplayName, ctrl.IdentifierID, true
	default:
		return "", 0, false
	}
}

func resolveFail(endpointType string, endpointID uuid.UUID, err, notFound error) (string, int64, bool) {
	if !errors.Is(err, notFound) {
		slog.Warn("device connection resolve failed",
			"device_type", endpointType,
			"id", endpointID.String(),
			"err", err,
		)
	}
	return "", 0, false
}
