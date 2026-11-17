package realtime

import (
	"context"

	"github.com/google/uuid"

	apppresence "mavlink-device-management-service/internal/application/presence"
)

const EventDeviceConnection = "device_connection"

type DeviceConnectionPayload struct {
	DeviceType string                     `json:"device_type"`
	Status     string                     `json:"status"`
	ID         string                     `json:"id"`
	DeviceInfo DeviceConnectionDeviceInfo `json:"device_info"`
}

type DeviceConnectionDeviceInfo struct {
	DisplayName  string `json:"display_name"`
	IdentifierID int64  `json:"identifier_id"`
}

// NotifyDeviceConnection broadcasts device_connection to the device_presence room.
func (s *Server) NotifyDeviceConnection(_ context.Context, notice apppresence.DeviceConnectionNotice) error {
	if s == nil || s.io == nil || notice.ID == uuid.Nil {
		return nil
	}
	return s.io.To(DevicePresenceRoom()).Emit(EventDeviceConnection, DeviceConnectionPayload{
		DeviceType: notice.DeviceType,
		Status:     notice.Status,
		ID:         notice.ID.String(),
		DeviceInfo: DeviceConnectionDeviceInfo{
			DisplayName:  notice.DisplayName,
			IdentifierID: notice.IdentifierID,
		},
	})
}
