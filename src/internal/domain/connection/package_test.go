package connection_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/connection"
)

func TestBuildPackageName(t *testing.T) {
	t.Parallel()
	got, err := connection.BuildPackageName("alpha-1", "link-1", 1000, "ctrl-1", 1001)
	if err != nil {
		t.Fatal(err)
	}
	if got != "alpha-1 link-1(1000) ctrl-1(1001).zip" {
		t.Fatalf("got=%q", got)
	}
	if _, err := connection.BuildPackageName("", "link-1", 1000, "ctrl-1", 1001); err != domain.ErrInvalidConnectionPackage {
		t.Fatalf("got %v", err)
	}
}

func TestNewPackage_Unused(t *testing.T) {
	t.Parallel()
	connID := uuid.MustParse("01900000-0000-7000-8000-0000000000c1")
	got, err := connection.NewPackage(connID, "alpha-1 link-1(1000) ctrl-1(1001).zip", []byte("zip"), testActor, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.ID.Version() != 7 {
		t.Fatalf("id=%v", got.ID)
	}
	if got.ConnectionID != connID || got.Used || got.UsedAt != nil {
		t.Fatalf("got=%+v", got)
	}
	if got.Name != "alpha-1 link-1(1000) ctrl-1(1001).zip" || string(got.BinaryData) != "zip" || got.CreatedBy != testActor {
		t.Fatalf("got=%+v", got)
	}
	if !got.ExpiresAt.Equal(got.CreatedAt.Add(time.Hour)) {
		t.Fatalf("expires_at=%v created_at=%v", got.ExpiresAt, got.CreatedAt)
	}
}

func TestPackageMarkUsed(t *testing.T) {
	t.Parallel()
	got, err := connection.NewPackage(uuid.MustParse("01900000-0000-7000-8000-0000000000c1"), "pkg.zip", []byte("zip"), testActor, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.MarkUsed(); err != nil {
		t.Fatal(err)
	}
	if !got.Used || got.UsedAt == nil {
		t.Fatalf("got=%+v", got)
	}
	if err := got.MarkUsed(); err != domain.ErrConnectionPackageNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestNewPackage_RejectsInvalid(t *testing.T) {
	t.Parallel()
	connID := uuid.MustParse("01900000-0000-7000-8000-0000000000c1")
	if _, err := connection.NewPackage(connID, "pkg.zip", []byte("zip"), uuid.Nil, time.Hour); err != domain.ErrInvalidCreatedBy {
		t.Fatalf("got %v", err)
	}
	if _, err := connection.NewPackage(uuid.Nil, "pkg.zip", []byte("zip"), testActor, time.Hour); err != domain.ErrInvalidConnection {
		t.Fatalf("got %v", err)
	}
	if _, err := connection.NewPackage(connID, "", []byte("zip"), testActor, time.Hour); err != domain.ErrInvalidConnectionPackage {
		t.Fatalf("got %v", err)
	}
	if _, err := connection.NewPackage(connID, "pkg.zip", nil, testActor, time.Hour); err != domain.ErrInvalidConnectionPackage {
		t.Fatalf("got %v", err)
	}
	if _, err := connection.NewPackage(connID, "pkg.zip", []byte("zip"), testActor, 0); err != domain.ErrInvalidConnectionPackage {
		t.Fatalf("got %v", err)
	}
	if !domain.IsValidation(domain.ErrInvalidConnectionPackage) {
		t.Fatal("want validation")
	}
}
