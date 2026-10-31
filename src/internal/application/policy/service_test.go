package policy_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	apppolicy "mavlink-device-management-service/internal/application/policy"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/outbox"
	"mavlink-device-management-service/internal/domain/policy"
)

func TestPublish_SetsPublishedByAndOutboxActor(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	pubs := &memPolicy{}
	events := &memOutbox{}
	svc := apppolicy.NewService(&memIdentities{}, &memGrants{}, pubs, events, memTx{}, config.OutboxConfig{Enabled: true, EventVersion: 1})
	got, err := svc.Publish(context.Background(), actor, "first publish")
	if err != nil {
		t.Fatal(err)
	}
	if got.PublishedBy == nil || *got.PublishedBy != actor {
		t.Fatalf("published_by=%v", got.PublishedBy)
	}
	if pubs.last.PublishedBy == nil || *pubs.last.PublishedBy != actor {
		t.Fatalf("stored published_by=%v", pubs.last.PublishedBy)
	}
	if events.last.Envelope.ActorID != actor.String() {
		t.Fatalf("outbox actorId=%q", events.last.Envelope.ActorID)
	}
}

type memIdentities struct{}

func (memIdentities) Create(context.Context, identity.Identity) error { return nil }
func (memIdentities) Update(context.Context, identity.Identity) error { return nil }
func (memIdentities) Get(context.Context, uuid.UUID) (identity.Identity, error) {
	return identity.Identity{}, nil
}
func (memIdentities) Delete(context.Context, uuid.UUID) error { return nil }
func (memIdentities) List(context.Context, identity.ListFilter) ([]identity.Identity, error) {
	return nil, nil
}
func (memIdentities) ListAll(context.Context) ([]identity.Identity, error) { return nil, nil }

type memGrants struct{}

func (memGrants) Create(context.Context, grant.Grant) error { return nil }
func (memGrants) Update(context.Context, grant.Grant) error { return nil }
func (memGrants) Get(context.Context, uuid.UUID) (grant.Grant, error) {
	return grant.Grant{}, nil
}
func (memGrants) List(context.Context, grant.ListFilter) ([]grant.Grant, error) {
	return nil, nil
}
func (memGrants) ListAll(context.Context) ([]grant.Grant, error) { return nil, nil }
func (memGrants) ExistsByIdentity(context.Context, uuid.UUID) (bool, error) { return false, nil }

type memPolicy struct {
	last policy.Publication
}

func (m *memPolicy) NextRevision(context.Context) (int64, error) { return 1, nil }
func (m *memPolicy) Create(_ context.Context, p policy.Publication) error {
	m.last = p
	return nil
}
func (m *memPolicy) Get(context.Context, uuid.UUID) (policy.Publication, error) {
	return policy.Publication{}, nil
}
func (m *memPolicy) List(context.Context, policy.ListFilter) ([]policy.Publication, error) {
	return nil, nil
}
func (m *memPolicy) MarkStatus(context.Context, uuid.UUID, string) error { return nil }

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
