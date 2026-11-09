package softwarepackage_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/google/uuid"

	appsoftwarepackage "mavlink-device-management-service/internal/application/softwarepackage"
	"mavlink-device-management-service/internal/domain"
	pkg "mavlink-device-management-service/internal/domain/softwarepackage"
)


func zipBinary(extra string) []byte {
	return append([]byte{0x50, 0x4b, 0x03, 0x04}, []byte(extra)...)
}

func TestCreate_ComputesChecksumAndPersists(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	binary := zipBinary("hello-agent")
	got, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name:             "agent",
		Description:      "desc",
		SoftwareType:     "DMLINK",
		OSType:           "LINUX",
		Version:          "1.2.3",
		IsLatest:         false,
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
	if got.CreatedBy == domain.LegacySystemActorID {
		t.Fatal("created_by must not be SystemActorID")
	}
	if got.FileFormat != pkg.FileFormatZIP {
		t.Fatalf("file_format=%q", got.FileFormat)
	}
	stored, ok := repo.byKey["DMLINK|LINUX|1.2.3"]
	if !ok || stored.ID != got.ID {
		t.Fatalf("repo: %+v", repo.byKey)
	}
}

func TestCreate_RejectsNonZIP(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	svc, err := appsoftwarepackage.NewService(&memPackages{byKey: map[string]pkg.Package{}}, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		BinaryData: []byte("not-zip"), OriginalFilename: "a.bin", ContentType: "application/octet-stream",
	})
	if err != domain.ErrInvalidSoftwarePackageFormat {
		t.Fatalf("got %v", err)
	}
}

func TestCreate_RejectsTooLarge(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 4})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name:             "agent",
		SoftwareType:     "DMLINK",
		OSType:           "LINUX",
		Version:          "1.0.0",
		IsLatest:         false,
		BinaryData:       zipBinary("12345"),
		OriginalFilename: "agent.bin",
		ContentType:      "application/octet-stream",
	})
	if err != domain.ErrSoftwarePackageTooLarge || !domain.IsValidation(err) {
		t.Fatalf("got %v", err)
	}
}

func TestCreate_IsLatestClearsFamily(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	first, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0", IsLatest: true,
		BinaryData: zipBinary("1"), OriginalFilename: "a.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !first.IsLatest {
		t.Fatal("first should be latest")
	}
	second, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "2.0.0", IsLatest: true,
		BinaryData: zipBinary("2"), OriginalFilename: "b.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !second.IsLatest {
		t.Fatal("second should be latest")
	}
	prev, err := svc.Get(context.Background(), first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if prev.IsLatest {
		t.Fatal("previous family member must not stay latest")
	}
	trueVal := true
	latest, _, err := svc.List(context.Background(), appsoftwarepackage.ListInput{
		Limit: 10, Page: 1, SoftwareType: "DMLINK", OSType: "LINUX", IsLatest: &trueVal,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(latest) != 1 || latest[0].ID != second.ID {
		t.Fatalf("latest list=%+v", latest)
	}
}

func TestCreate_Conflict(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	in := appsoftwarepackage.CreateInput{
		Name:             "agent",
		SoftwareType:     "DMLINK",
		OSType:           "LINUX",
		Version:          "1.0.0",
		IsLatest:         false,
		BinaryData:       zipBinary("bin"),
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
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Create(context.Background(), uuid.Nil, appsoftwarepackage.CreateInput{
		Name:             "agent",
		SoftwareType:     "DMLINK",
		OSType:           "LINUX",
		Version:          "1.0.0",
		IsLatest:         false,
		BinaryData:       zipBinary("bin"),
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
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []appsoftwarepackage.CreateInput{
		{Name: "a", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0", BinaryData: zipBinary("1"), OriginalFilename: "a.bin", ContentType: "application/octet-stream"},
		{Name: "b", SoftwareType: "DMLINK", OSType: "WINDOWS", Version: "1.0.0", BinaryData: zipBinary("2"), OriginalFilename: "b.exe", ContentType: "application/octet-stream"},
		{Name: "c", SoftwareType: "GCS_CONNECTOR", OSType: "LINUX", Version: "2.0.0", BinaryData: zipBinary("3"), OriginalFilename: "c.bin", ContentType: "application/octet-stream"},
	} {
		if _, err := svc.Create(context.Background(), actor, in); err != nil {
			t.Fatal(err)
		}
	}
	got, _, err := svc.List(context.Background(), appsoftwarepackage.ListInput{
		Limit: 10, Page: 1, SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0", Status: "ACTIVE",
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
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = svc.List(context.Background(), appsoftwarepackage.ListInput{Limit: 10, Page: 1, SoftwareType: "OTHER"})
	if err != domain.ErrInvalidSoftwareType {
		t.Fatalf("got %v", err)
	}
}

func TestDeactivate_MarksInactive(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}, byID: map[uuid.UUID]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	created, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("bin"), OriginalFilename: "agent.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Deactivate(context.Background(), actor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != pkg.StatusInactive || got.DeactivatedAt == nil || got.DeactivatedBy == nil {
		t.Fatalf("got=%+v", got)
	}
	if _, err := svc.Deactivate(context.Background(), actor, created.ID); err != domain.ErrAlreadyInactive {
		t.Fatalf("got %v", err)
	}
	activated, err := svc.Activate(context.Background(), actor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if activated.Status != pkg.StatusActive || activated.DeactivatedAt != nil || activated.DeactivatedBy != nil {
		t.Fatalf("activated=%+v", activated)
	}
	if _, err := svc.Activate(context.Background(), actor, created.ID); err != domain.ErrAlreadyActive {
		t.Fatalf("got %v", err)
	}
}

func TestGet_ReturnsMetadataWithoutBinary(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	created, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", Description: "note", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("payload"), OriginalFilename: "agent.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "agent" || got.Description != "note" || got.Checksum == "" || got.OriginalFilename != "agent.bin" {
		t.Fatalf("got=%+v", got)
	}
	if len(got.BinaryData) != 0 {
		t.Fatalf("binary leaked: %d bytes", len(got.BinaryData))
	}
	if _, err := svc.Get(context.Background(), uuid.MustParse("01900000-0000-7000-8000-0000000000ff")); err != domain.ErrSoftwarePackageNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestDownload_RequiresActive(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	created, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("payload"), OriginalFilename: "agent.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Download(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(got.BinaryData) != string(zipBinary("payload")) || got.OriginalFilename != "agent.bin" {
		t.Fatalf("download=%+v", got)
	}
	if _, err := svc.Deactivate(context.Background(), actor, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Download(context.Background(), created.ID); err != domain.ErrSoftwarePackageInactive {
		t.Fatalf("got %v", err)
	}
}

func TestDelete_RemovesRow(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("bin"), OriginalFilename: "agent.bin", ContentType: "application/octet-stream",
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
	byID  map[uuid.UUID]pkg.Package
}

func (m *memPackages) ensure() {
	if m.byKey == nil {
		m.byKey = map[string]pkg.Package{}
	}
	if m.byID == nil {
		m.byID = map[uuid.UUID]pkg.Package{}
	}
}

func (m *memPackages) Create(_ context.Context, p pkg.Package) error {
	m.ensure()
	key := string(p.SoftwareType) + "|" + string(p.OSType) + "|" + p.Version
	if _, ok := m.byKey[key]; ok {
		return domain.ErrSoftwarePackageConflict
	}
	m.byKey[key] = p
	m.byID[p.ID] = p
	return nil
}

func (m *memPackages) Get(_ context.Context, id uuid.UUID) (pkg.Package, error) {
	m.ensure()
	p, ok := m.byID[id]
	if !ok {
		return pkg.Package{}, domain.ErrSoftwarePackageNotFound
	}
	out := p
	out.BinaryData = nil
	return out, nil
}

func (m *memPackages) GetWithBinary(_ context.Context, id uuid.UUID) (pkg.Package, error) {
	m.ensure()
	p, ok := m.byID[id]
	if !ok {
		return pkg.Package{}, domain.ErrSoftwarePackageNotFound
	}
	return p, nil
}

func (m *memPackages) GetLatestWithBinary(_ context.Context, softwareType pkg.SoftwareType, osType pkg.OSType) (pkg.Package, error) {
	m.ensure()
	for _, p := range m.byKey {
		if p.SoftwareType == softwareType && p.OSType == osType && p.IsLatest && p.Status == pkg.StatusActive {
			return p, nil
		}
	}
	return pkg.Package{}, domain.ErrSoftwarePackageNotFound
}

func (m *memPackages) Update(_ context.Context, p pkg.Package) error {
	m.ensure()
	if _, ok := m.byID[p.ID]; !ok {
		return domain.ErrSoftwarePackageNotFound
	}
	key := string(p.SoftwareType) + "|" + string(p.OSType) + "|" + p.Version
	m.byKey[key] = p
	m.byID[p.ID] = p
	return nil
}

func (m *memPackages) ClearLatest(_ context.Context, softwareType pkg.SoftwareType, osType pkg.OSType) error {
	m.ensure()
	for key, p := range m.byKey {
		if p.SoftwareType == softwareType && p.OSType == osType && p.IsLatest {
			p.IsLatest = false
			m.byKey[key] = p
			m.byID[p.ID] = p
		}
	}
	return nil
}

func (m *memPackages) List(_ context.Context, filter pkg.ListFilter) ([]pkg.Package, int, error) {
	m.ensure()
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
		if filter.IsLatest != nil && p.IsLatest != *filter.IsLatest {
			continue
		}
		out = append(out, p)
	}
	return out, len(out), nil
}

func (m *memPackages) Delete(_ context.Context, id uuid.UUID) error {
	m.ensure()
	p, ok := m.byID[id]
	if !ok {
		return domain.ErrSoftwarePackageNotFound
	}
	key := string(p.SoftwareType) + "|" + string(p.OSType) + "|" + p.Version
	delete(m.byKey, key)
	delete(m.byID, id)
	return nil
}

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
