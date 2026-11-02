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

func newDMLinkService(t *testing.T, repo *memDMLinks, counters *memCounters) *appdmlink.Service {
	t.Helper()
	return appdmlink.NewService(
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

type storedDMLink struct {
	link        domdmlink.Link
	materialEnc []byte
	encKeyID    string
}

type memDMLinks struct {
	rows []storedDMLink
}

func (m *memDMLinks) Create(_ context.Context, link domdmlink.Link, materialEnc []byte, encKeyID string) error {
	m.rows = append(m.rows, storedDMLink{
		link:        link,
		materialEnc: append([]byte(nil), materialEnc...),
		encKeyID:    encKeyID,
	})
	return nil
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
