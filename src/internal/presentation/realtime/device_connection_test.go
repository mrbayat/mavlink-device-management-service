package realtime

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	apppresence "mavlink-device-management-service/internal/application/presence"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

func TestDeviceConnectionPayloadJSON(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	raw, err := json.Marshal(DeviceConnectionPayload{
		DeviceType: dompresence.TypeDMLink,
		Status:     apppresence.DeviceStatusConnected,
		ID:         id.String(),
		DeviceInfo: DeviceConnectionDeviceInfo{
			DisplayName:  "Hangar-1",
			IdentifierID: 1000,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"device_type":"dm_link","status":"connected","id":"01900000-0000-7000-8000-0000000000aa","device_info":{"display_name":"Hangar-1","identifier_id":1000}}`
	if string(raw) != want {
		t.Fatalf("json=%s", raw)
	}
	if EventDeviceConnection != "device_connection" {
		t.Fatalf("event=%q", EventDeviceConnection)
	}
}

func TestNotifyDeviceConnection_NilServerSafe(t *testing.T) {
	t.Parallel()
	var s *Server
	err := s.NotifyDeviceConnection(context.Background(), apppresence.DeviceConnectionNotice{
		DeviceType: dompresence.TypeDMLink,
		Status:     apppresence.DeviceStatusDisconnected,
		ID:         uuid.MustParse("01900000-0000-7000-8000-0000000000aa"),
	})
	if err != nil {
		t.Fatal(err)
	}
}
