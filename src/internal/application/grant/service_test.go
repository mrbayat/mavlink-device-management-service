package grant_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	appgrant "mavlink-device-management-service/internal/application/grant"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/outbox"
)

func TestCreate_WritesActorNotSystem(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	deviceID := uuid.MustParse("0193b000-0000-7000-8000-000000000001")
	gcsID := uuid.MustParse("0193b000-0000-7000-8000-000000000002")
	idents := &memIdentities{byID: map[uuid.UUID]identity.Identity{
		deviceID: {ID: deviceID, Role: identity.RoleDevice, DisplayName: "dev"},
		gcsID:    {ID: gcsID, Role: identity.RoleGCS, DisplayName: "gcs"},
	}}
	grants := &memGrants{byID: map[uuid.UUID]grant.Grant{}}
	events := &memOutbox{}
	svc := appgrant.NewService(idents, grants, memTx{}, events, config.OutboxConfig{Enabled: true, EventVersion: 1})
	got, err := svc.Create(context.Background(), actor, deviceID.String(), gcsID.String())
	if err != nil {
		t.Fatal(err)
	}
	if got.CreatedBy != actor || got.UpdatedBy != actor {
		t.Fatalf("grant actors: %+v", got)
	}
	if got.CreatedBy == identity.SystemActorID {
		t.Fatal("created_by must not be SystemActorID")
	}
	if events.last.Envelope.ActorID != actor.String() {
		t.Fatalf("outbox actorId=%q", events.last.Envelope.ActorID)
	}
}

type memIdentities struct {
	byID map[uuid.UUID]identity.Identity
}

func (m *memIdentities) Create(context.Context, identity.Identity) error { return nil }
func (m *memIdentities) Update(context.Context, identity.Identity) error { return nil }
func (m *memIdentities) Get(_ context.Context, id uuid.UUID) (identity.Identity, error) {
	got, ok := m.byID[id]
	if !ok {
		return identity.Identity{}, domain.ErrIdentityNotFound
	}
	return got, nil
}
func (m *memIdentities) Delete(context.Context, uuid.UUID) error { return domain.ErrIdentityNotFound }
func (m *memIdentities) List(context.Context, identity.ListFilter) ([]identity.Identity, error) {
	return nil, nil
}
func (m *memIdentities) ListAll(context.Context) ([]identity.Identity, error) { return nil, nil }

type memGrants struct {
	byID map[uuid.UUID]grant.Grant
}

func (m *memGrants) Create(_ context.Context, g grant.Grant) error {
	m.byID[g.ID] = g
	return nil
}
func (m *memGrants) Update(_ context.Context, g grant.Grant) error {
	m.byID[g.ID] = g
	return nil
}
func (m *memGrants) Get(_ context.Context, id uuid.UUID) (grant.Grant, error) {
	return m.byID[id], nil
}
func (m *memGrants) List(context.Context, grant.ListFilter) ([]grant.Grant, error) {
	return nil, nil
}
func (m *memGrants) ListAll(context.Context) ([]grant.Grant, error) { return nil, nil }
func (m *memGrants) ExistsByIdentity(_ context.Context, identityID uuid.UUID) (bool, error) {
	for _, g := range m.byID {
		if g.DeviceID == identityID || g.GCSID == identityID {
			return true, nil
		}
	}
	return false, nil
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
