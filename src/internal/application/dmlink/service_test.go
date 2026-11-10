package dmlink_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	appdmlink "mavlink-device-management-service/internal/application/dmlink"
	"mavlink-device-management-service/internal/domain"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

const testSettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func TestCreate_AllocatesIdentifierAndSealsCert(t *testing.T) {
	t.Parallel()
	repo := &memDMLinks{}
	counters := &memCounters{next: domdmlink.MinIdentifierID}
	svc := newDMLinkService(t, repo, counters)
	got, err := svc.Create(context.Background(), testActor, " link-1 ", "  note  ")
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "link-1" || got.Description != "note" {
		t.Fatalf("names=%+v", got)
	}
	wantLink := domdmlink.ClientLink{Mode: "serial", Device: "/dev/ttyACM0", Baud: 115200}
	if got.ClientLink != wantLink {
		t.Fatalf("clientLink=%+v want=%+v", got.ClientLink, wantLink)
	}
	if got.IdentifierID != domdmlink.MinIdentifierID || got.Status != domdmlink.StatusActive {
		t.Fatalf("got=%+v", got)
	}
	if got.Fingerprint == "" || len(got.Fingerprint) != 64 {
		t.Fatalf("fingerprint=%q", got.Fingerprint)
	}
	if got.CreatedBy != testActor || got.UpdatedBy != testActor {
		t.Fatalf("actors=%+v", got)
	}
	if len(repo.rows) != 1 {
		t.Fatalf("rows=%d", len(repo.rows))
	}
	row := repo.rows[0]
	if row.link.ID != got.ID || row.link.IdentifierID != got.IdentifierID {
		t.Fatalf("stored=%+v", row.link)
	}
	if len(row.materialEnc) == 0 || row.encKeyID == "" {
		t.Fatalf("sealed=%+v", row)
	}
	if counters.lastType != domdmlink.CounterType {
		t.Fatalf("counter type=%s", counters.lastType)
	}
}

func TestCreate_RejectsInvalidDisplayName(t *testing.T) {
	t.Parallel()
	svc := newDMLinkService(t, &memDMLinks{}, &memCounters{next: domdmlink.MinIdentifierID})
	_, err := svc.Create(context.Background(), testActor, strings.Repeat("n", 51), "")
	if err != domain.ErrInvalidDisplayName {
		t.Fatalf("got %v", err)
	}
}

func TestCreate_RejectsLowIdentifier(t *testing.T) {
	t.Parallel()
	svc := newDMLinkService(t, &memDMLinks{}, &memCounters{next: 999})
	_, err := svc.Create(context.Background(), testActor, "link-1", "")
	if err != domain.ErrInvalidDMLinkIdentifier {
		t.Fatalf("got %v", err)
	}
}

func TestList_AppliesFiltersAndOffset(t *testing.T) {
	t.Parallel()
	online := true
	repo := &memDMLinks{rows: []storedDMLink{
		{link: domdmlink.Link{DisplayName: "link-1", Status: domdmlink.StatusActive, IdentifierID: 1000}},
		{link: domdmlink.Link{DisplayName: "other", Status: domdmlink.StatusInactive, IdentifierID: 1001}},
		{link: domdmlink.Link{DisplayName: "link-2", Status: domdmlink.StatusActive, IdentifierID: 1002}},
	}}
	svc := newDMLinkService(t, repo, &memCounters{next: domdmlink.MinIdentifierID})
	got, _, err := svc.List(context.Background(), appdmlink.ListInput{
		Limit: 1, Page: 2, Status: "ACTIVE", DisplayName: "link", IdentifierID: 0, Online: &online,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].DisplayName != "link-2" {
		t.Fatalf("got=%+v", got)
	}
	if repo.last.Status != domdmlink.StatusActive || repo.last.DisplayName != "link" {
		t.Fatalf("filter=%+v", repo.last)
	}
	if repo.last.Online == nil || !*repo.last.Online {
		t.Fatalf("online filter=%v", repo.last.Online)
	}
	if repo.last.Limit != 1 || repo.last.Offset != 1 {
		t.Fatalf("page=%+v", repo.last)
	}
}

func TestList_RejectsInvalidStatus(t *testing.T) {
	t.Parallel()
	svc := newDMLinkService(t, &memDMLinks{}, &memCounters{})
	_, _, err := svc.List(context.Background(), appdmlink.ListInput{Limit: 10, Page: 1, Status: "FLYING"})
	if err != domain.ErrInvalidStatus {
		t.Fatalf("got %v", err)
	}
}

func TestDeactivateActivate_Lifecycle(t *testing.T) {
	t.Parallel()
	repo := &memDMLinks{}
	svc := newDMLinkService(t, repo, &memCounters{next: domdmlink.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "link-1", "")
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.Deactivate(context.Background(), testActor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domdmlink.StatusInactive || got.DeactivatedAt == nil || got.DeactivatedBy == nil {
		t.Fatalf("got=%+v", got)
	}
	stored, err := repo.Get(context.Background(), created.ID)
	if err != nil || stored.Status != domdmlink.StatusInactive {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
	if _, err := svc.Deactivate(context.Background(), testActor, created.ID); err != domain.ErrDMLinkAlreadyInactive {
		t.Fatalf("got %v", err)
	}

	activated, err := svc.Activate(context.Background(), testActor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if activated.Status != domdmlink.StatusActive || activated.DeactivatedAt != nil || activated.DeactivatedBy != nil {
		t.Fatalf("activated=%+v", activated)
	}
	if _, err := svc.Activate(context.Background(), testActor, created.ID); err != domain.ErrDMLinkAlreadyActive {
		t.Fatalf("got %v", err)
	}
}

func TestActivate_NotFound(t *testing.T) {
	t.Parallel()
	svc := newDMLinkService(t, &memDMLinks{}, &memCounters{})
	_, err := svc.Activate(context.Background(), testActor, uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrDMLinkNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestGet_ReturnsLink(t *testing.T) {
	t.Parallel()
	svc := newDMLinkService(t, &memDMLinks{}, &memCounters{next: domdmlink.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "link-1", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != created.ID || got.DisplayName != created.DisplayName {
		t.Fatalf("got=%+v", got)
	}
}

func TestGet_NotFound(t *testing.T) {
	t.Parallel()
	svc := newDMLinkService(t, &memDMLinks{}, &memCounters{})
	_, err := svc.Get(context.Background(), uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrDMLinkNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestGetMaterial_DecryptsSeal(t *testing.T) {
	t.Parallel()
	repo := &memDMLinks{}
	svc := newDMLinkService(t, repo, &memCounters{next: domdmlink.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "link-1", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetMaterial(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Certificate == "" || got.PrivateKey == "" {
		t.Fatalf("material empty: %+v", got)
	}
	if got.Certificate != created.Certificate || got.PrivateKey != created.PrivateKey {
		t.Fatalf("pem mismatch")
	}
	if got.Fingerprint != created.Fingerprint {
		t.Fatalf("fingerprint=%s", got.Fingerprint)
	}
	if len(repo.rows) != 1 || len(repo.rows[0].materialEnc) == 0 {
		t.Fatalf("seal missing: %+v", repo.rows)
	}
}

func TestGetMaterial_NotFound(t *testing.T) {
	t.Parallel()
	svc := newDMLinkService(t, &memDMLinks{}, &memCounters{})
	_, err := svc.GetMaterial(context.Background(), uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrDMLinkNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestUpdate_PersistsFields(t *testing.T) {
	t.Parallel()
	repo := &memDMLinks{}
	svc := newDMLinkService(t, repo, &memCounters{next: domdmlink.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "link-1", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Update(context.Background(), testActor, created.ID, " link-2 ", "  note  ")
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "link-2" || got.Description != "note" {
		t.Fatalf("got=%+v", got)
	}
	if got.Status != domdmlink.StatusActive || got.Fingerprint != created.Fingerprint {
		t.Fatalf("immutable=%+v", got)
	}
	stored, err := repo.Get(context.Background(), created.ID)
	if err != nil || stored.DisplayName != "link-2" || stored.Description != "note" {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	t.Parallel()
	svc := newDMLinkService(t, &memDMLinks{}, &memCounters{})
	_, err := svc.Update(context.Background(), testActor, uuid.MustParse("01900000-0000-7000-8000-0000000000ff"), "link-1", "")
	if err != domain.ErrDMLinkNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestDelete_SoftDeletesAndHides(t *testing.T) {
	t.Parallel()
	repo := &memDMLinks{}
	svc := newDMLinkService(t, repo, &memCounters{next: domdmlink.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "link-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(context.Background(), testActor, created.ID); err != nil {
		t.Fatal(err)
	}
	if len(repo.rows) != 1 || repo.rows[0].link.DeletedAt == nil || repo.rows[0].link.DeletedBy == nil {
		t.Fatalf("stored=%+v", repo.rows)
	}
	if _, err := repo.Get(context.Background(), created.ID); err != domain.ErrDMLinkNotFound {
		t.Fatalf("get after delete: %v", err)
	}
	if err := svc.Delete(context.Background(), testActor, created.ID); err != domain.ErrDMLinkNotFound {
		t.Fatalf("second delete: %v", err)
	}
}

func newDMLinkService(t *testing.T, repo *memDMLinks, counters *memCounters) *appdmlink.Service {
	t.Helper()
	return appdmlink.NewService(
		repo,
		counters,
		mustCASource(t),
		appcert.NewIssuer(),
		mustCipher(t),
		memTx{},
		domdmlink.ClientLink{Mode: "serial", Device: "/dev/ttyACM0", Baud: 115200},
	)
}

func mustCipher(t *testing.T) *appcrypto.SettingsCipher {
	t.Helper()
	cipher, err := appcrypto.NewSettingsCipher(testSettingsKey, "v1")
	if err != nil {
		t.Fatal(err)
	}
	return cipher
}

func mustCASource(t *testing.T) *memCASource {
	t.Helper()
	issued, err := appcert.NewIssuer().IssueCA()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	return &memCASource{settings: domsettings.Settings{
		CA: domsettings.CAConfig{
			Certificate: issued.Certificate,
			PrivateKey:  issued.PrivateKey,
			Fingerprint: issued.Fingerprint,
			NotBefore:   issued.NotBefore,
			NotAfter:    issued.NotAfter,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}}
}

type memCASource struct {
	settings domsettings.Settings
}

func (m *memCASource) GetMaterial(context.Context) (domsettings.Settings, error) {
	return m.settings, nil
}

type storedDMLink struct {
	link        domdmlink.Link
	materialEnc []byte
	encKeyID    string
}

type memDMLinks struct {
	rows []storedDMLink
	last domdmlink.ListFilter
}

func (m *memDMLinks) Create(_ context.Context, link domdmlink.Link, materialEnc []byte, encKeyID string) error {
	m.rows = append(m.rows, storedDMLink{
		link:        link,
		materialEnc: append([]byte(nil), materialEnc...),
		encKeyID:    encKeyID,
	})
	return nil
}

func (m *memDMLinks) Update(_ context.Context, link domdmlink.Link) error {
	for i, row := range m.rows {
		if row.link.ID == link.ID && row.link.DeletedAt == nil {
			m.rows[i].link = link
			return nil
		}
	}
	return domain.ErrDMLinkNotFound
}

func (m *memDMLinks) Get(_ context.Context, id uuid.UUID) (domdmlink.Link, error) {
	for _, row := range m.rows {
		if row.link.ID == id && row.link.DeletedAt == nil {
			return row.link, nil
		}
	}
	return domdmlink.Link{}, domain.ErrDMLinkNotFound
}

func (m *memDMLinks) GetMaterial(_ context.Context, id uuid.UUID) (domdmlink.Link, []byte, string, error) {
	for _, row := range m.rows {
		if row.link.ID == id && row.link.DeletedAt == nil {
			return row.link, append([]byte(nil), row.materialEnc...), row.encKeyID, nil
		}
	}
	return domdmlink.Link{}, nil, "", domain.ErrDMLinkNotFound
}

func (m *memDMLinks) List(_ context.Context, filter domdmlink.ListFilter) ([]domdmlink.Link, int, error) {
	m.last = filter
	var out []domdmlink.Link
	for _, row := range m.rows {
		if row.link.DeletedAt != nil {
			continue
		}
		if filter.Status != "" && row.link.Status != filter.Status {
			continue
		}
		if filter.DisplayName != "" && !strings.Contains(row.link.DisplayName, filter.DisplayName) {
			continue
		}
		if filter.IdentifierID > 0 && row.link.IdentifierID != filter.IdentifierID {
			continue
		}
		out = append(out, row.link)
	}
	total := len(out)
	if filter.Offset >= total {
		return nil, total, nil
	}
	end := filter.Offset + filter.Limit
	if end > total {
		end = total
	}
	return out[filter.Offset:end], total, nil
}

func (m *memDMLinks) ListAll(context.Context) ([]domdmlink.Link, error) {
	var out []domdmlink.Link
	for _, row := range m.rows {
		if row.link.DeletedAt != nil {
			continue
		}
		out = append(out, row.link)
	}
	return out, nil
}

type memCounters struct {
	next     int64
	lastType string
}

func (m *memCounters) Next(_ context.Context, counterType string) (int64, error) {
	m.lastType = counterType
	return m.next, nil
}

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
