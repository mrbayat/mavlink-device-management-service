package userpresence

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestOnSocketConnected_FirstSocketSetsPresence(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	store := &fakeStore{counts: map[uuid.UUID]int64{}}
	users := &fakeUsers{}
	svc := NewService(store, users)
	fixed := time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return fixed }

	svc.OnSocketConnected(context.Background(), id)
	if store.counts[id] != 1 {
		t.Fatalf("count=%d", store.counts[id])
	}
	if users.presenceSets != 1 || !users.lastOnline || users.lastAt != fixed {
		t.Fatalf("presenceSets=%d lastOnline=%v at=%v", users.presenceSets, users.lastOnline, users.lastAt)
	}
	if users.touches != 0 {
		t.Fatalf("touches=%d want 0 (combined into SetPresence)", users.touches)
	}

	svc.OnSocketConnected(context.Background(), id)
	if store.counts[id] != 2 {
		t.Fatalf("count=%d", store.counts[id])
	}
	if users.presenceSets != 1 {
		t.Fatalf("second connect must not write DB, presenceSets=%d", users.presenceSets)
	}
}

func TestOnSocketDisconnected_LastSocketSetsOffline(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	store := &fakeStore{counts: map[uuid.UUID]int64{id: 2}}
	users := &fakeUsers{lastOnline: true}
	svc := NewService(store, users)

	svc.OnSocketDisconnected(context.Background(), id)
	if store.counts[id] != 1 || users.presenceSets != 0 || users.touches != 0 {
		t.Fatalf("count=%d presenceSets=%d touches=%d", store.counts[id], users.presenceSets, users.touches)
	}
	svc.OnSocketDisconnected(context.Background(), id)
	if store.counts[id] != 0 {
		t.Fatalf("count=%d", store.counts[id])
	}
	if users.presenceSets != 1 || users.lastOnline {
		t.Fatalf("presenceSets=%d lastOnline=%v", users.presenceSets, users.lastOnline)
	}
}

func TestOnSocketHeartbeat_DoesNotSetPresence(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000cc")
	store := &fakeStore{counts: map[uuid.UUID]int64{id: 1}, refreshOK: true, touchOK: true}
	users := &fakeUsers{}
	svc := NewService(store, users)

	svc.OnSocketHeartbeat(context.Background(), id)
	svc.OnSocketHeartbeat(context.Background(), id)
	svc.OnSocketHeartbeat(context.Background(), id)
	if store.refreshN != 3 {
		t.Fatalf("refreshN=%d", store.refreshN)
	}
	if users.presenceSets != 0 {
		t.Fatalf("presenceSets=%d want 0", users.presenceSets)
	}
	if users.touches != 1 {
		t.Fatalf("touches=%d want 1", users.touches)
	}
}

func TestOnSocketHeartbeat_RepairsMissingKey(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000dd")
	store := &fakeStore{counts: map[uuid.UUID]int64{}, refreshOK: false, touchOK: true}
	users := &fakeUsers{}
	svc := NewService(store, users)

	svc.OnSocketHeartbeat(context.Background(), id)
	if store.counts[id] != 1 {
		t.Fatalf("count=%d", store.counts[id])
	}
	if users.presenceSets != 1 || !users.lastOnline {
		t.Fatalf("presenceSets=%d lastOnline=%v", users.presenceSets, users.lastOnline)
	}
}

func TestIsOnline(t *testing.T) {
	t.Parallel()
	a := uuid.MustParse("01900000-0000-7000-8000-0000000000a1")
	store := &fakeStore{counts: map[uuid.UUID]int64{a: 2}}
	svc := NewService(store, &fakeUsers{})
	online, err := svc.IsOnline(context.Background(), a)
	if err != nil || !online {
		t.Fatalf("online=%v err=%v", online, err)
	}
}

type fakeStore struct {
	counts    map[uuid.UUID]int64
	refreshN  int
	refreshOK bool
	touchOK   bool
	touchHit  bool
}

func (f *fakeStore) Incr(_ context.Context, userID uuid.UUID) (int64, error) {
	f.counts[userID]++
	return f.counts[userID], nil
}

func (f *fakeStore) Decr(_ context.Context, userID uuid.UUID) (int64, error) {
	if f.counts[userID] <= 0 {
		f.counts[userID] = 0
		return 0, nil
	}
	f.counts[userID]--
	return f.counts[userID], nil
}

func (f *fakeStore) RefreshTTL(context.Context, uuid.UUID) (bool, error) {
	f.refreshN++
	return f.refreshOK, nil
}

func (f *fakeStore) Get(_ context.Context, userID uuid.UUID) (int64, error) {
	return f.counts[userID], nil
}

func (f *fakeStore) TryMarkActivityTouch(context.Context, uuid.UUID) (bool, error) {
	if !f.touchOK {
		return true, nil
	}
	if f.touchHit {
		return false, nil
	}
	f.touchHit = true
	return true, nil
}

type fakeUsers struct {
	touches      int
	presenceSets int
	lastAt       time.Time
	lastOnline   bool
}

func (f *fakeUsers) TouchLastActivity(_ context.Context, _ uuid.UUID, at time.Time) error {
	f.touches++
	f.lastAt = at
	return nil
}

func (f *fakeUsers) SetPresence(_ context.Context, _ uuid.UUID, online bool, at time.Time) error {
	f.presenceSets++
	f.lastOnline = online
	f.lastAt = at
	return nil
}
