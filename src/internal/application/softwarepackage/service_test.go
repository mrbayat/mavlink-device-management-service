package softwarepackage_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/google/uuid"

	appsoftwarepackage "mavlink-device-management-service/internal/application/softwarepackage"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/identity"
	pkg "mavlink-device-management-service/internal/domain/softwarepackage"
)

func TestCreate_ComputesChecksumAndPersists(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	binary := []byte("hello-agent")
	got, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name:             "agent",
		Description:      "desc",
		SoftwareType:     "AGENT",
		OSType:           "LINUX",
		Version:          "1.2.3",
		BinaryData:       binary,
		OriginalFilename: "agent.bin",
		ContentType:      "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(binary)
	want := hex.EncodeToString(sum[:])
	if got.Checksum != want {
		t.Fatalf("checksum=%q want=%q", got.Checksum, want)
	}
	if got.CreatedBy != actor || got.UpdatedBy != actor {
		t.Fatalf("actors: %+v", got)
	}
	if got.CreatedBy == identity.SystemActorID {
		t.Fatal("created_by must not be SystemActorID")
	}
	stored, ok := repo.byKey["AGENT|LINUX|1.2.3"]
	if !ok || stored.ID != got.ID {
		t.Fatalf("repo: %+v", repo.byKey)
	}
}

func TestCreate_RejectsTooLarge(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, appsoftwarepackage.Policy{MaxUploadBytes: 4})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name:             "agent",
		SoftwareType:     "AGENT",
		OSType:           "LINUX",
		Version:          "1.0.0",
		BinaryData:       []byte("12345"),
		OriginalFilename: "agent.bin",
		ContentType:      "application/octet-stream",
	})
	if err != domain.ErrSoftwarePackageTooLarge || !domain.IsValidation(err) {
		t.Fatalf("got %v", err)
	}
}

func TestCreate_Conflict(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	in := appsoftwarepackage.CreateInput{
		Name:             "agent",
		SoftwareType:     "AGENT",
		OSType:           "LINUX",
		Version:          "1.0.0",
		BinaryData:       []byte("bin"),
		OriginalFilename: "agent.bin",
		ContentType:      "application/octet-stream",
	}
	if _, err := svc.Create(context.Background(), actor, in); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(context.Background(), actor, in); err != domain.ErrSoftwarePackageConflict {
		t.Fatalf("got %v", err)
	}
}

func TestCreate_RejectsNilActor(t *testing.T) {
	t.Parallel()
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Create(context.Background(), uuid.Nil, appsoftwarepackage.CreateInput{
		Name:             "agent",
		SoftwareType:     "AGENT",
		OSType:           "LINUX",
		Version:          "1.0.0",
		BinaryData:       []byte("bin"),
		OriginalFilename: "agent.bin",
		ContentType:      "application/octet-stream",
	})
	if err != domain.ErrInvalidCreatedBy {
		t.Fatalf("got %v", err)
	}
}

type memPackages struct {
	byKey map[string]pkg.Package
}

func (m *memPackages) Create(_ context.Context, p pkg.Package) error {
	key := string(p.SoftwareType) + "|" + string(p.OSType) + "|" + p.Version
	if _, ok := m.byKey[key]; ok {
		return domain.ErrSoftwarePackageConflict
	}
	m.byKey[key] = p
	return nil
}
