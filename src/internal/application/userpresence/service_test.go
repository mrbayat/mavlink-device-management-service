package userpresence

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestOnSocketConnected_FirstSocketTouches(t *testing.T) {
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
	if users.touches != 1 || users.lastAt != fixed {
		t.Fatalf("touches=%d at=%v", users.touches, users.lastAt)
	}

	svc.OnSocketConnected(context.Background(), id)
	if store.counts[id] != 2 {
		t.Fatalf("count=%d", store.counts[id])
	}
	if users.touches != 1 {
		t.Fatalf("second connect must not touch, touches=%d", users.touches)
	}
}

func TestOnSocketDisconnected_LastSocketTouches(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	store := &fakeStore{counts: map[uuid.UUID]int64{id: 2}}
	users := &fakeUsers{}
	svc := NewService(store, users)

	svc.OnSocketDisconnected(context.Background(), id)
	if store.counts[id] != 1 || users.touches != 0 {
		t.Fatalf("count=%d touches=%d", store.counts[id], users.touches)
	}
	svc.OnSocketDisconnected(context.Background(), id)
	if store.counts[id] != 0 {
		t.Fatalf("count=%d", store.counts[id])
	}
	if users.touches != 1 {
		t.Fatalf("touches=%d", users.touches)
	}
}

func TestOnSocketHeartbeat_ThrottlesTouch(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000cc")
	store := &fakeStore{counts: map[uuid.UUID]int64{id: 1}, touchOK: true}
	users := &fakeUsers{}
	svc := NewService(store, users)

	svc.OnSocketHeartbeat(context.Background(), id)
	svc.OnSocketHeartbeat(context.Background(), id)
	svc.OnSocketHeartbeat(context.Background(), id)
	if store.refreshN != 3 {
		t.Fatalf("refreshN=%d", store.refreshN)
	}
	if users.touches != 1 {
		t.Fatalf("touches=%d want 1", users.touches)
	}
}

func TestIsOnlineAndAreOnline(t *testing.T) {
	t.Parallel()
	a := uuid.MustParse("01900000-0000-7000-8000-0000000000a1")
	b := uuid.MustParse("01900000-0000-7000-8000-0000000000a2")
	store := &fakeStore{counts: map[uuid.UUID]int64{a: 2}}
	svc := NewService(store, &fakeUsers{})

	online, err := svc.IsOnline(context.Background(), a)
	if err != nil || !online {
		t.Fatalf("a online=%v err=%v", online, err)
	}
	online, err = svc.IsOnline(context.Background(), b)
	if err != nil || online {
		t.Fatalf("b online=%v err=%v", online, err)
	}
	got, err := svc.AreOnline(context.Background(), []uuid.UUID{a, b})
	if err != nil {
		t.Fatal(err)
	}
	if !got[a] || got[b] {
		t.Fatalf("%v", got)
	}
}

func TestDecrFloorZero(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000dd")
	store := &fakeStore{counts: map[uuid.UUID]int64{}}
	svc := NewService(store, &fakeUsers{})
	svc.OnSocketDisconnected(context.Background(), id)
	if store.counts[id] != 0 {
		t.Fatalf("count=%d", store.counts[id])
	}
}

type fakeStore struct {
	counts   map[uuid.UUID]int64
	refreshN int
	touchOK  bool
	touchHit bool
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

func (f *fakeStore) RefreshTTL(context.Context, uuid.UUID) error {
	f.refreshN++
	return nil
}

func (f *fakeStore) Get(_ context.Context, userID uuid.UUID) (int64, error) {
	return f.counts[userID], nil
}

func (f *fakeStore) AreOnline(_ context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	out := make(map[uuid.UUID]bool, len(userIDs))
	for _, id := range userIDs {
		out[id] = f.counts[id] > 0
	}
	return out, nil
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
	touches int
	lastAt  time.Time
}

func (f *fakeUsers) TouchLastActivity(_ context.Context, _ uuid.UUID, at time.Time) error {
	f.touches++
	f.lastAt = at
	return nil
}
