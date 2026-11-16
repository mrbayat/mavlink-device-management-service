package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

func newTestPresenceStore(t *testing.T, ttl, touchTTL time.Duration) (*miniredis.Miniredis, *UserPresenceStore) {
	t.Helper()
	mr := miniredis.RunT(t)
	store := &UserPresenceStore{
		redis:            goredis.NewClient(&goredis.Options{Addr: mr.Addr()}),
		keyPrefix:        "user:presence:",
		ttl:              ttl,
		activityTouchTTL: touchTTL,
	}
	return mr, store
}

func TestUserPresenceStore_IncrDecrFloor(t *testing.T) {
	t.Parallel()
	_, store := newTestPresenceStore(t, 90*time.Second, 5*time.Minute)
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	ctx := context.Background()

	n, err := store.Incr(ctx, id)
	if err != nil || n != 1 {
		t.Fatalf("incr1 n=%d err=%v", n, err)
	}
	n, err = store.Incr(ctx, id)
	if err != nil || n != 2 {
		t.Fatalf("incr2 n=%d err=%v", n, err)
	}
	got, err := store.Get(ctx, id)
	if err != nil || got != 2 {
		t.Fatalf("get=%d err=%v", got, err)
	}
	n, err = store.Decr(ctx, id)
	if err != nil || n != 1 {
		t.Fatalf("decr1 n=%d err=%v", n, err)
	}
	n, err = store.Decr(ctx, id)
	if err != nil || n != 0 {
		t.Fatalf("decr0 n=%d err=%v", n, err)
	}
	n, err = store.Decr(ctx, id)
	if err != nil || n != 0 {
		t.Fatalf("decr missing n=%d err=%v", n, err)
	}
	got, err = store.Get(ctx, id)
	if err != nil || got != 0 {
		t.Fatalf("get=%d err=%v", got, err)
	}
}

func TestUserPresenceStore_AtomicIncrTTLAndThrottle(t *testing.T) {
	t.Parallel()
	mr, store := newTestPresenceStore(t, 90*time.Second, time.Minute)
	a := uuid.MustParse("01900000-0000-7000-8000-0000000000a1")
	ctx := context.Background()
	if _, err := store.Incr(ctx, a); err != nil {
		t.Fatal(err)
	}
	if mr.TTL(store.key(a)) <= 0 {
		t.Fatal("incr must set TTL atomically")
	}
	ok, err := store.RefreshTTL(ctx, a)
	if err != nil || !ok {
		t.Fatalf("refresh ok=%v err=%v", ok, err)
	}
	ok, err = store.RefreshTTL(ctx, uuid.MustParse("01900000-0000-7000-8000-0000000000a2"))
	if err != nil || ok {
		t.Fatalf("missing key refresh ok=%v err=%v", ok, err)
	}
	ok, err = store.TryMarkActivityTouch(ctx, a)
	if err != nil || !ok {
		t.Fatalf("first touch ok=%v err=%v", ok, err)
	}
	ok, err = store.TryMarkActivityTouch(ctx, a)
	if err != nil || ok {
		t.Fatalf("throttled ok=%v err=%v", ok, err)
	}
}

func TestUserPresenceStore_AreOnline(t *testing.T) {
	t.Parallel()
	_, store := newTestPresenceStore(t, 90*time.Second, time.Minute)
	a := uuid.MustParse("01900000-0000-7000-8000-0000000000b1")
	b := uuid.MustParse("01900000-0000-7000-8000-0000000000b2")
	ctx := context.Background()
	if _, err := store.Incr(ctx, a); err != nil {
		t.Fatal(err)
	}
	online, err := store.AreOnline(ctx, []uuid.UUID{a, b})
	if err != nil {
		t.Fatal(err)
	}
	if !online[a] || online[b] {
		t.Fatalf("%v", online)
	}
	empty, err := store.AreOnline(ctx, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty=%v err=%v", empty, err)
	}
}

func TestUserPresenceStore_ValidateRejectsBadConfig(t *testing.T) {
	t.Parallel()
	mr := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	ctx := context.Background()
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000c1")

	badPrefix := &UserPresenceStore{redis: client, keyPrefix: "", ttl: time.Minute}
	if _, err := badPrefix.Incr(ctx, id); err == nil {
		t.Fatal("empty prefix must fail")
	}
	badTTL := &UserPresenceStore{redis: client, keyPrefix: "user:presence:", ttl: 0}
	if _, err := badTTL.Incr(ctx, id); err == nil {
		t.Fatal("zero ttl must fail")
	}
	if _, err := (*UserPresenceStore)(nil).Incr(ctx, id); err == nil {
		t.Fatal("nil store must fail")
	}
}

func TestNewUserPresenceStore_WiresClient(t *testing.T) {
	t.Parallel()
	mr := miniredis.RunT(t)
	c := &Client{inner: goredis.NewClient(&goredis.Options{Addr: mr.Addr()})}
	store := NewUserPresenceStore(c, "  user:presence:  ", 90*time.Second, 5*time.Minute)
	if store.keyPrefix != "user:presence:" {
		t.Fatalf("prefix=%q", store.keyPrefix)
	}
	n, err := store.Incr(context.Background(), uuid.MustParse("01900000-0000-7000-8000-0000000000d1"))
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}
