package connection_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/connection"
)

func TestNewPackage_Unused(t *testing.T) {
	t.Parallel()
	connID := uuid.MustParse("01900000-0000-7000-8000-0000000000c1")
	got, err := connection.NewPackage(connID, []byte("zip"), testActor, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.ID.Version() != 7 {
		t.Fatalf("id=%v", got.ID)
	}
	if got.ConnectionID != connID || got.Used || got.UsedAt != nil {
		t.Fatalf("got=%+v", got)
	}
	if string(got.BinaryData) != "zip" || got.CreatedBy != testActor {
		t.Fatalf("got=%+v", got)
	}
	if !got.ExpiresAt.Equal(got.CreatedAt.Add(time.Hour)) {
		t.Fatalf("expires_at=%v created_at=%v", got.ExpiresAt, got.CreatedAt)
	}
}

func TestNewPackage_RejectsInvalid(t *testing.T) {
	t.Parallel()
	connID := uuid.MustParse("01900000-0000-7000-8000-0000000000c1")
	if _, err := connection.NewPackage(connID, []byte("zip"), uuid.Nil, time.Hour); err != domain.ErrInvalidCreatedBy {
		t.Fatalf("got %v", err)
	}
	if _, err := connection.NewPackage(uuid.Nil, []byte("zip"), testActor, time.Hour); err != domain.ErrInvalidConnection {
		t.Fatalf("got %v", err)
	}
	if _, err := connection.NewPackage(connID, nil, testActor, time.Hour); err != domain.ErrInvalidConnectionPackage {
		t.Fatalf("got %v", err)
	}
	if _, err := connection.NewPackage(connID, []byte("zip"), testActor, 0); err != domain.ErrInvalidConnectionPackage {
		t.Fatalf("got %v", err)
	}
	if !domain.IsValidation(domain.ErrInvalidConnectionPackage) {
		t.Fatal("want validation")
	}
}
