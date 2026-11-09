package gcscontroller_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	appgcscontroller "mavlink-device-management-service/internal/application/gcscontroller"
	"mavlink-device-management-service/internal/domain"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

const testSettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func TestCreate_AllocatesIdentifierAndSealsCert(t *testing.T) {
	t.Parallel()
	repo := &memGCSControllers{}
	counters := &memCounters{next: domgcscontroller.MinIdentifierID}
	svc := newGCSControllerService(t, repo, counters)
	got, err := svc.Create(context.Background(), testActor, " ctrl-1 ", "  note  ", "192.168.1.10", 14550)
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "ctrl-1" || got.Description != "note" {
		t.Fatalf("names=%+v", got)
	}
	if got.IP != "192.168.1.10" || got.Port != 14550 {
		t.Fatalf("listen=%s:%d", got.IP, got.Port)
	}
	if got.IdentifierID != domgcscontroller.MinIdentifierID || got.Status != domgcscontroller.StatusActive {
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
	if row.controller.ID != got.ID || row.controller.IdentifierID != got.IdentifierID {
		t.Fatalf("stored=%+v", row.controller)
	}
	if len(row.materialEnc) == 0 || row.encKeyID == "" {
		t.Fatalf("sealed=%+v", row)
	}
	if counters.lastType != domgcscontroller.CounterType {
		t.Fatalf("counter type=%s", counters.lastType)
	}
}

func TestCreate_RejectsInvalidDisplayName(t *testing.T) {
	t.Parallel()
	svc := newGCSControllerService(t, &memGCSControllers{}, &memCounters{next: domgcscontroller.MinIdentifierID})
	_, err := svc.Create(context.Background(), testActor, strings.Repeat("n", 51), "", "192.168.1.10", 14550)
	if err != domain.ErrInvalidDisplayName {
		t.Fatalf("got %v", err)
	}
}

func TestCreate_RejectsLowIdentifier(t *testing.T) {
	t.Parallel()
	svc := newGCSControllerService(t, &memGCSControllers{}, &memCounters{next: 0})
	_, err := svc.Create(context.Background(), testActor, "ctrl-1", "", "192.168.1.10", 14550)
	if err != domain.ErrInvalidGCSControllerIdentifier {
		t.Fatalf("got %v", err)
	}
}

func TestList_AppliesFiltersAndOffset(t *testing.T) {
	t.Parallel()
	repo := &memGCSControllers{rows: []storedGCSController{
		{controller: domgcscontroller.Controller{DisplayName: "ctrl-1", Status: domgcscontroller.StatusActive, IdentifierID: 1}},
		{controller: domgcscontroller.Controller{DisplayName: "other", Status: domgcscontroller.StatusInactive, IdentifierID: 2}},
		{controller: domgcscontroller.Controller{DisplayName: "ctrl-2", Status: domgcscontroller.StatusActive, IdentifierID: 3}},
	}}
	svc := newGCSControllerService(t, repo, &memCounters{next: domgcscontroller.MinIdentifierID})
	online := true
	got, _, err := svc.List(context.Background(), appgcscontroller.ListInput{
		Limit: 1, Page: 2, Status: "ACTIVE", DisplayName: "ctrl", IdentifierID: 0, Online: &online,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].DisplayName != "ctrl-2" {
		t.Fatalf("got=%+v", got)
	}
	if repo.last.Status != domgcscontroller.StatusActive || repo.last.DisplayName != "ctrl" {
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
	svc := newGCSControllerService(t, &memGCSControllers{}, &memCounters{})
	_, _, err := svc.List(context.Background(), appgcscontroller.ListInput{Limit: 10, Page: 1, Status: "FLYING"})
	if err != domain.ErrInvalidStatus {
		t.Fatalf("got %v", err)
	}
}

func TestDeactivateActivate_Lifecycle(t *testing.T) {
	t.Parallel()
	repo := &memGCSControllers{}
	svc := newGCSControllerService(t, repo, &memCounters{next: domgcscontroller.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "ctrl-1", "", "192.168.1.10", 14550)
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.Deactivate(context.Background(), testActor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domgcscontroller.StatusInactive || got.DeactivatedAt == nil || got.DeactivatedBy == nil {
		t.Fatalf("got=%+v", got)
	}
	stored, err := repo.Get(context.Background(), created.ID)
	if err != nil || stored.Status != domgcscontroller.StatusInactive {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
	if _, err := svc.Deactivate(context.Background(), testActor, created.ID); err != domain.ErrGCSControllerAlreadyInactive {
		t.Fatalf("got %v", err)
	}

	activated, err := svc.Activate(context.Background(), testActor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if activated.Status != domgcscontroller.StatusActive || activated.DeactivatedAt != nil || activated.DeactivatedBy != nil {
		t.Fatalf("activated=%+v", activated)
	}
	if _, err := svc.Activate(context.Background(), testActor, created.ID); err != domain.ErrGCSControllerAlreadyActive {
		t.Fatalf("got %v", err)
	}
}

func TestActivate_NotFound(t *testing.T) {
	t.Parallel()
	svc := newGCSControllerService(t, &memGCSControllers{}, &memCounters{})
	_, err := svc.Activate(context.Background(), testActor, uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrGCSControllerNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestGet_ReturnsController(t *testing.T) {
	t.Parallel()
	svc := newGCSControllerService(t, &memGCSControllers{}, &memCounters{next: domgcscontroller.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "ctrl-1", "", "192.168.1.10", 14550)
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
	svc := newGCSControllerService(t, &memGCSControllers{}, &memCounters{})
	_, err := svc.Get(context.Background(), uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrGCSControllerNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestGetMaterial_DecryptsSeal(t *testing.T) {
	t.Parallel()
	repo := &memGCSControllers{}
	svc := newGCSControllerService(t, repo, &memCounters{next: domgcscontroller.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "ctrl-1", "", "192.168.1.10", 14550)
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
	svc := newGCSControllerService(t, &memGCSControllers{}, &memCounters{})
	_, err := svc.GetMaterial(context.Background(), uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrGCSControllerNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestUpdate_PersistsFields(t *testing.T) {
	t.Parallel()
	repo := &memGCSControllers{}
	svc := newGCSControllerService(t, repo, &memCounters{next: domgcscontroller.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "ctrl-1", "", "192.168.1.10", 14550)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Update(context.Background(), testActor, created.ID, " ctrl-2 ", "  note  ", "10.0.0.5", 5760)
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "ctrl-2" || got.Description != "note" {
		t.Fatalf("got=%+v", got)
	}
	if got.IP != "10.0.0.5" || got.Port != 5760 {
		t.Fatalf("listen=%s:%d", got.IP, got.Port)
	}
	if got.Status != domgcscontroller.StatusActive || got.Fingerprint != created.Fingerprint {
		t.Fatalf("immutable=%+v", got)
	}
	stored, err := repo.Get(context.Background(), created.ID)
	if err != nil || stored.DisplayName != "ctrl-2" || stored.Description != "note" {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	t.Parallel()
	svc := newGCSControllerService(t, &memGCSControllers{}, &memCounters{})
	_, err := svc.Update(context.Background(), testActor, uuid.MustParse("01900000-0000-7000-8000-0000000000ff"), "ctrl-1", "", "192.168.1.10", 14550)
	if err != domain.ErrGCSControllerNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestDelete_SoftDeletesAndHides(t *testing.T) {
	t.Parallel()
	repo := &memGCSControllers{}
	svc := newGCSControllerService(t, repo, &memCounters{next: domgcscontroller.MinIdentifierID})
	created, err := svc.Create(context.Background(), testActor, "ctrl-1", "", "192.168.1.10", 14550)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(context.Background(), testActor, created.ID); err != nil {
		t.Fatal(err)
	}
	if len(repo.rows) != 1 || repo.rows[0].controller.DeletedAt == nil || repo.rows[0].controller.DeletedBy == nil {
		t.Fatalf("stored=%+v", repo.rows)
	}
	if _, err := repo.Get(context.Background(), created.ID); err != domain.ErrGCSControllerNotFound {
		t.Fatalf("get after delete: %v", err)
	}
	if err := svc.Delete(context.Background(), testActor, created.ID); err != domain.ErrGCSControllerNotFound {
		t.Fatalf("second delete: %v", err)
	}
}

func newGCSControllerService(t *testing.T, repo *memGCSControllers, counters *memCounters) *appgcscontroller.Service {
	t.Helper()
	return appgcscontroller.NewService(
		repo,
		counters,
		mustCASource(t),
		appcert.NewIssuer(),
		mustCipher(t),
		memTx{},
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

type storedGCSController struct {
	controller  domgcscontroller.Controller
	materialEnc []byte
	encKeyID    string
}

type memGCSControllers struct {
	rows []storedGCSController
	last domgcscontroller.ListFilter
}

func (m *memGCSControllers) Create(_ context.Context, controller domgcscontroller.Controller, materialEnc []byte, encKeyID string) error {
	m.rows = append(m.rows, storedGCSController{
		controller:  controller,
		materialEnc: append([]byte(nil), materialEnc...),
		encKeyID:    encKeyID,
	})
	return nil
}

func (m *memGCSControllers) Update(_ context.Context, controller domgcscontroller.Controller) error {
	for i, row := range m.rows {
		if row.controller.ID == controller.ID && row.controller.DeletedAt == nil {
			m.rows[i].controller = controller
			return nil
		}
	}
	return domain.ErrGCSControllerNotFound
}

func (m *memGCSControllers) Get(_ context.Context, id uuid.UUID) (domgcscontroller.Controller, error) {
	for _, row := range m.rows {
		if row.controller.ID == id && row.controller.DeletedAt == nil {
			return row.controller, nil
		}
	}
	return domgcscontroller.Controller{}, domain.ErrGCSControllerNotFound
}

func (m *memGCSControllers) GetMaterial(_ context.Context, id uuid.UUID) (domgcscontroller.Controller, []byte, string, error) {
	for _, row := range m.rows {
		if row.controller.ID == id && row.controller.DeletedAt == nil {
			return row.controller, append([]byte(nil), row.materialEnc...), row.encKeyID, nil
		}
	}
	return domgcscontroller.Controller{}, nil, "", domain.ErrGCSControllerNotFound
}

func (m *memGCSControllers) List(_ context.Context, filter domgcscontroller.ListFilter) ([]domgcscontroller.Controller, int, error) {
	m.last = filter
	var out []domgcscontroller.Controller
	for _, row := range m.rows {
		if row.controller.DeletedAt != nil {
			continue
		}
		if filter.Status != "" && row.controller.Status != filter.Status {
			continue
		}
		if filter.DisplayName != "" && !strings.Contains(row.controller.DisplayName, filter.DisplayName) {
			continue
		}
		if filter.IdentifierID > 0 && row.controller.IdentifierID != filter.IdentifierID {
			continue
		}
		out = append(out, row.controller)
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

func (m *memGCSControllers) ListAll(context.Context) ([]domgcscontroller.Controller, error) {
	var out []domgcscontroller.Controller
	for _, row := range m.rows {
		if row.controller.DeletedAt != nil {
			continue
		}
		out = append(out, row.controller)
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
