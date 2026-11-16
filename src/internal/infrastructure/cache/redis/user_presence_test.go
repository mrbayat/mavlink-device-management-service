package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

func TestUserPresenceStore_IncrDecrFloor(t *testing.T) {
	t.Parallel()
	mr := miniredis.RunT(t)
	store := &UserPresenceStore{
		redis:            goredis.NewClient(&goredis.Options{Addr: mr.Addr()}),
		keyPrefix:        "user:presence:",
		ttl:              90 * time.Second,
		activityTouchTTL: 5 * time.Minute,
	}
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
	got, err := store.Get(ctx, id)
	if err != nil || got != 0 {
		t.Fatalf("get=%d err=%v", got, err)
	}
}

func TestUserPresenceStore_AreOnlineAndThrottle(t *testing.T) {
	t.Parallel()
	mr := miniredis.RunT(t)
	store := &UserPresenceStore{
		redis:            goredis.NewClient(&goredis.Options{Addr: mr.Addr()}),
		keyPrefix:        "user:presence:",
		ttl:              90 * time.Second,
		activityTouchTTL: time.Minute,
	}
	a := uuid.MustParse("01900000-0000-7000-8000-0000000000a1")
	b := uuid.MustParse("01900000-0000-7000-8000-0000000000a2")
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
	ok, err := store.TryMarkActivityTouch(ctx, a)
	if err != nil || !ok {
		t.Fatalf("first touch ok=%v err=%v", ok, err)
	}
	ok, err = store.TryMarkActivityTouch(ctx, a)
	if err != nil || ok {
		t.Fatalf("throttled ok=%v err=%v", ok, err)
	}
}
