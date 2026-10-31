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

func TestList_FiltersAndPagination(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []appsoftwarepackage.CreateInput{
		{Name: "a", SoftwareType: "AGENT", OSType: "LINUX", Version: "1.0.0", BinaryData: []byte("1"), OriginalFilename: "a.bin", ContentType: "application/octet-stream"},
		{Name: "b", SoftwareType: "AGENT", OSType: "WINDOWS", Version: "1.0.0", BinaryData: []byte("2"), OriginalFilename: "b.exe", ContentType: "application/octet-stream"},
		{Name: "c", SoftwareType: "GCS_CONNECTOR", OSType: "LINUX", Version: "2.0.0", BinaryData: []byte("3"), OriginalFilename: "c.bin", ContentType: "application/octet-stream"},
	} {
		if _, err := svc.Create(context.Background(), actor, in); err != nil {
			t.Fatal(err)
		}
	}
	got, err := svc.List(context.Background(), appsoftwarepackage.ListInput{
		Limit: 10, Page: 1, SoftwareType: "AGENT", OSType: "LINUX", Version: "1.0.0", Status: "ACTIVE",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "a" {
		t.Fatalf("got=%+v", got)
	}
}

func TestList_RejectsInvalidFilter(t *testing.T) {
	t.Parallel()
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.List(context.Background(), appsoftwarepackage.ListInput{Limit: 10, Page: 1, SoftwareType: "OTHER"})
	if err != domain.ErrInvalidSoftwareType {
		t.Fatalf("got %v", err)
	}
}

func TestDelete_RemovesRow(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "AGENT", OSType: "LINUX", Version: "1.0.0",
		BinaryData: []byte("bin"), OriginalFilename: "agent.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(context.Background(), actor, got.ID); err != nil {
		t.Fatal(err)
	}
	if len(repo.byKey) != 0 {
		t.Fatalf("repo still has rows: %+v", repo.byKey)
	}
	if err := svc.Delete(context.Background(), actor, got.ID); err != domain.ErrSoftwarePackageNotFound {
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

func (m *memPackages) List(_ context.Context, filter pkg.ListFilter) ([]pkg.Package, error) {
	out := make([]pkg.Package, 0)
	for _, p := range m.byKey {
		if filter.SoftwareType != "" && p.SoftwareType != filter.SoftwareType {
			continue
		}
		if filter.OSType != "" && p.OSType != filter.OSType {
			continue
		}
		if filter.Version != "" && p.Version != filter.Version {
			continue
		}
		if filter.Status != "" && p.Status != filter.Status {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (m *memPackages) Delete(_ context.Context, id uuid.UUID) error {
	for key, p := range m.byKey {
		if p.ID == id {
			delete(m.byKey, key)
			return nil
		}
	}
	return domain.ErrSoftwarePackageNotFound
}
