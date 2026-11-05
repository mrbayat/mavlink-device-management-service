package presence_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/presence"
)

func TestEndpointStatus_ValidateOnline(t *testing.T) {
	t.Parallel()
	session := uuid.Must(uuid.NewV7())
	router := uuid.Must(uuid.NewV7())
	now := time.Now().UTC()
	s := presence.EndpointStatus{
		EndpointType:     presence.TypeDMLink,
		EndpointID:       uuid.Must(uuid.NewV7()),
		Online:           true,
		CurrentSessionID: &session,
		RouterInstanceID: &router,
		LastConnectedAt:  &now,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestEndpointStatus_ValidateOffline(t *testing.T) {
	t.Parallel()
	reason := presence.ReasonStale
	now := time.Now().UTC()
	s := presence.EndpointStatus{
		EndpointType:         presence.TypeGCSController,
		EndpointID:           uuid.Must(uuid.NewV7()),
		Online:               false,
		LastDisconnectedAt:   &now,
		LastDisconnectReason: &reason,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestEndpointStatus_ValidateRejectsBadPairs(t *testing.T) {
	t.Parallel()
	session := uuid.Must(uuid.NewV7())
	now := time.Now().UTC()

	cases := []presence.EndpointStatus{
		{EndpointType: "drone", EndpointID: uuid.Must(uuid.NewV7()), Online: false},
		{EndpointType: presence.TypeDMLink, EndpointID: uuid.Nil, Online: false},
		{EndpointType: presence.TypeDMLink, EndpointID: uuid.Must(uuid.NewV7()), Online: true},
		{
			EndpointType: presence.TypeDMLink, EndpointID: uuid.Must(uuid.NewV7()),
			Online: false, CurrentSessionID: &session,
		},
		{
			EndpointType: presence.TypeDMLink, EndpointID: uuid.Must(uuid.NewV7()),
			Online: false, LastDisconnectReason: strPtr("boom"),
		},
	}
	for i, s := range cases {
		s.CreatedAt = now
		s.UpdatedAt = now
		if err := s.Validate(); !errors.Is(err, domain.ErrInvalidPresenceEndpointStatus) {
			t.Fatalf("case %d: want ErrInvalidPresenceEndpointStatus, got %v", i, err)
		}
	}
}

func strPtr(s string) *string { return &s }
