package identity_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	appidentity "mavlink-device-management-service/internal/application/identity"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/identitycertificate"
	"mavlink-device-management-service/internal/domain/outbox"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

const (
	validFP         = "311167ae99fb06e79c06ebd255811de17a698bad60993e2dacbfe1cfb7ac5b40"
	testSettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="
)

func TestCreate_WritesActorAndClientCert(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memIdentities{byID: map[uuid.UUID]identity.Identity{}}
	certs := &memIdentityCerts{}
	events := &memOutbox{}
	svc := newIdentityService(t, repo, certs, events, config.OutboxConfig{Enabled: true, EventVersion: 1})
	got, err := svc.Create(context.Background(), actor, identity.RoleDevice, "device-a", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.CreatedBy != actor || got.UpdatedBy != actor {
		t.Fatalf("identity actors: %+v", got)
	}
	if got.Fingerprint == "" || len(got.Fingerprint) != 64 {
		t.Fatalf("fingerprint=%q", got.Fingerprint)
	}
	if events.last.Envelope.ActorID != actor.String() {
		t.Fatalf("outbox actorId=%q", events.last.Envelope.ActorID)
	}
	if len(certs.rows) != 1 {
		t.Fatalf("certs=%d", len(certs.rows))
	}
	row := certs.rows[0]
	if row.cert.IdentityID != got.ID || row.cert.Fingerprint != got.Fingerprint {
		t.Fatalf("cert=%+v", row.cert)
	}
	if len(row.materialEnc) == 0 || row.encKeyID == "" {
		t.Fatalf("sealed=%+v", row)
	}
}

func TestSetFingerprint_WritesActorAndEvent(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memIdentities{byID: map[uuid.UUID]identity.Identity{}}
	events := &memOutbox{}
	svc := newIdentityService(t, repo, &memIdentityCerts{}, events, config.OutboxConfig{Enabled: true, EventVersion: 1})
	got, err := svc.Create(context.Background(), actor, identity.RoleDevice, "device-a", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err = svc.SetFingerprint(context.Background(), actor, got.ID, validFP)
	if err != nil {
		t.Fatal(err)
	}
	if got.Fingerprint != validFP || got.UpdatedBy != actor {
		t.Fatalf("got=%+v", got)
	}
	if events.last.EventType != outbox.IdentityFingerprintSet {
		t.Fatalf("event=%q", events.last.EventType)
	}
}

func TestSetFingerprint_ConflictOnOtherIdentity(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	otherFP := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	repo := &memIdentities{byID: map[uuid.UUID]identity.Identity{}}
	svc := newIdentityService(t, repo, &memIdentityCerts{}, nil, config.OutboxConfig{})
	first, err := svc.Create(context.Background(), actor, identity.RoleDevice, "device-a", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetFingerprint(context.Background(), actor, first.ID, validFP); err != nil {
		t.Fatal(err)
	}
	second, err := svc.Create(context.Background(), actor, identity.RoleGCS, "gcs-a", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetFingerprint(context.Background(), actor, second.ID, validFP); err != domain.ErrFingerprintConflict {
		t.Fatalf("got %v", err)
	}
	replaced, err := svc.SetFingerprint(context.Background(), actor, first.ID, otherFP)
	if err != nil {
		t.Fatal(err)
	}
	if replaced.Fingerprint != otherFP {
		t.Fatalf("replace=%q", replaced.Fingerprint)
	}
}

func TestDelete_RemovesRow(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memIdentities{byID: map[uuid.UUID]identity.Identity{}}
	events := &memOutbox{}
	svc := newIdentityService(t, repo, &memIdentityCerts{}, events, config.OutboxConfig{Enabled: true, EventVersion: 1})
	got, err := svc.Create(context.Background(), actor, identity.RoleDevice, "device-a", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(context.Background(), actor, got.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(context.Background(), got.ID); err != domain.ErrIdentityNotFound {
		t.Fatalf("got %v", err)
	}
	if events.last.EventType != outbox.IdentityDeleted {
		t.Fatalf("event=%q", events.last.EventType)
	}
	if err := svc.Delete(context.Background(), actor, got.ID); err != domain.ErrIdentityNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestDelete_RejectsWhenGrantsExist(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memIdentities{byID: map[uuid.UUID]identity.Identity{}}
	grants := &memGrants{byIdentity: map[uuid.UUID]bool{}}
	svc := appidentity.NewService(
		repo, grants, &memIdentityCerts{}, mustCASource(t), appcert.NewIssuer(), mustCipher(t), memTx{}, nil, config.OutboxConfig{},
	)
	got, err := svc.Create(context.Background(), actor, identity.RoleDevice, "device-a", "")
	if err != nil {
		t.Fatal(err)
	}
	grants.byIdentity[got.ID] = true
	if err := svc.Delete(context.Background(), actor, got.ID); err != domain.ErrIdentityHasGrants {
		t.Fatalf("got %v", err)
	}
	if _, err := repo.Get(context.Background(), got.ID); err != nil {
		t.Fatal(err)
	}
}

func newIdentityService(
	t *testing.T,
	repo *memIdentities,
	certs *memIdentityCerts,
	events *memOutbox,
	cfg config.OutboxConfig,
) *appidentity.Service {
	t.Helper()
	return appidentity.NewService(
		repo, &memGrants{}, certs, mustCASource(t), appcert.NewIssuer(), mustCipher(t), memTx{}, events, cfg,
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

type memIdentityCerts struct {
	rows []storedCert
}

type storedCert struct {
	cert        identitycertificate.Certificate
	materialEnc []byte
	encKeyID    string
}

func (m *memIdentityCerts) Create(_ context.Context, cert identitycertificate.Certificate, materialEnc []byte, encKeyID string) error {
	m.rows = append(m.rows, storedCert{cert: cert, materialEnc: append([]byte(nil), materialEnc...), encKeyID: encKeyID})
	return nil
}

type memIdentities struct {
	byID map[uuid.UUID]identity.Identity
}

func (m *memIdentities) Create(_ context.Context, id identity.Identity) error {
	if err := m.uniqueFingerprint(id); err != nil {
		return err
	}
	m.byID[id.ID] = id
	return nil
}
func (m *memIdentities) Update(_ context.Context, id identity.Identity) error {
	if err := m.uniqueFingerprint(id); err != nil {
		return err
	}
	m.byID[id.ID] = id
	return nil
}
func (m *memIdentities) Get(_ context.Context, id uuid.UUID) (identity.Identity, error) {
	got, ok := m.byID[id]
	if !ok {
		return identity.Identity{}, domain.ErrIdentityNotFound
	}
	return got, nil
}
func (m *memIdentities) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.byID[id]; !ok {
		return domain.ErrIdentityNotFound
	}
	delete(m.byID, id)
	return nil
}
func (m *memIdentities) uniqueFingerprint(id identity.Identity) error {
	if id.Fingerprint == "" {
		return nil
	}
	for otherID, row := range m.byID {
		if otherID != id.ID && row.Fingerprint == id.Fingerprint {
			return domain.ErrFingerprintConflict
		}
	}
	return nil
}
func (m *memIdentities) List(context.Context, identity.ListFilter) ([]identity.Identity, error) {
	return nil, nil
}
func (m *memIdentities) ListAll(context.Context) ([]identity.Identity, error) { return nil, nil }

type memGrants struct {
	byIdentity map[uuid.UUID]bool
}

func (m *memGrants) Create(context.Context, grant.Grant) error { return nil }
func (m *memGrants) Update(context.Context, grant.Grant) error { return nil }
func (m *memGrants) Get(context.Context, uuid.UUID) (grant.Grant, error) {
	return grant.Grant{}, domain.ErrGrantNotFound
}
func (m *memGrants) List(context.Context, grant.ListFilter) ([]grant.Grant, error) {
	return nil, nil
}
func (m *memGrants) ListAll(context.Context) ([]grant.Grant, error) { return nil, nil }
func (m *memGrants) ExistsByIdentity(_ context.Context, identityID uuid.UUID) (bool, error) {
	return m.byIdentity[identityID], nil
}

type memOutbox struct{ last outbox.Event }

func (m *memOutbox) Save(_ context.Context, ev outbox.Event) error { m.last = ev; return nil }
func (m *memOutbox) ClaimPending(context.Context, int) ([]outbox.Event, error) {
	return nil, nil
}
func (m *memOutbox) ClaimOldestPolicy(context.Context) (outbox.Event, bool, error) {
	return outbox.Event{}, false, nil
}
func (m *memOutbox) MarkPublished(context.Context, []uuid.UUID) error         { return nil }
func (m *memOutbox) MarkFailed(context.Context, uuid.UUID, string, int) error { return nil }
func (m *memOutbox) MarkRetry(context.Context, uuid.UUID, string) error       { return nil }

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
