package policy_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/policy"
)

func TestNewPublication_SetsPublishedBy(t *testing.T) {
	t.Parallel()
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	got, err := policy.NewPublication(3, "note", time.Now().UTC(), policy.Snapshot{}, actor)
	if err != nil {
		t.Fatal(err)
	}
	if got.PublishedBy == nil || *got.PublishedBy != actor {
		t.Fatalf("published_by=%v", got.PublishedBy)
	}
	if *got.PublishedBy == identity.SystemActorID {
		t.Fatal("published_by must not be SystemActorID")
	}
}

func TestNewPublication_RejectsNilActor(t *testing.T) {
	t.Parallel()
	_, err := policy.NewPublication(1, "note", time.Now().UTC(), policy.Snapshot{}, uuid.Nil)
	if err != domain.ErrInvalidCreatedBy {
		t.Fatalf("got %v", err)
	}
}
