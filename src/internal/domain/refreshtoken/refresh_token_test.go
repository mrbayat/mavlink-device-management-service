package refreshtoken

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/user"
)

func TestNewRefreshToken_StartsLiveWithoutFamily(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	token := NewRefreshToken(NewRefreshTokenInput{
		TokenHash: "hash",
		JTI:       testJTI,
		UserID:    testUserID,
		SessionID: testSession,
		Role:      user.RoleAdmin,
		ExpiresAt: now.Add(time.Hour),
		Now:       now,
	})
	if token.Generation != 0 || token.FamilyID != nil || !token.IsActive || token.RevokedAt != nil {
		t.Fatalf("%+v", token)
	}
	if !token.CreatedAt.Equal(now) || token.Role != user.RoleAdmin {
		t.Fatalf("%+v", token)
	}
}

func TestNewRefreshToken_ZeroNowUsesWallClock(t *testing.T) {
	before := time.Now().UTC().Add(-time.Second)
	token := NewRefreshToken(NewRefreshTokenInput{TokenHash: "h", ExpiresAt: time.Now().Add(time.Hour)})
	after := time.Now().UTC().Add(time.Second)
	if token.CreatedAt.Before(before) || token.CreatedAt.After(after) {
		t.Fatal(token.CreatedAt)
	}
	if token.CreatedAt.Location() != time.UTC {
		t.Fatalf("created at not UTC: %v", token.CreatedAt.Location())
	}
}

func TestAsSuccessorOf_CopiesFamilyAndIncrementsGeneration(t *testing.T) {
	previous := liveRow()
	previous.Generation = 7
	familyID := testFamily
	previous.FamilyID = &familyID

	next := liveRow()
	next.Generation = 99
	other := uuid.MustParse("0193b000-0000-7000-8000-000000000099")
	next.FamilyID = &other
	next.AsSuccessorOf(previous)

	if next.Generation != 8 {
		t.Fatalf("generation = %d", next.Generation)
	}
	if next.FamilyID == nil || *next.FamilyID != familyID {
		t.Fatalf("family = %v", next.FamilyID)
	}
}

func TestAsSuccessorOf_NilFamilyStaysNil(t *testing.T) {
	next := liveRow()
	next.AsSuccessorOf(liveRow())
	if next.FamilyID != nil || next.Generation != 1 {
		t.Fatalf("%+v", next)
	}
}

func TestJoinFamily_SetsIDOnly(t *testing.T) {
	row := liveRow()
	row.Generation = 4
	row.JoinFamily(testFamily)
	if row.FamilyID == nil || *row.FamilyID != testFamily || row.Generation != 4 {
		t.Fatalf("%+v", row)
	}
}

func TestString_RedactsSuccessor(t *testing.T) {
	token := liveRow()
	secret := "super-secret-successor-jwt"
	token.SuccessorTokenEnc = []byte(secret)
	text := token.String()
	if strings.Contains(text, secret) {
		t.Fatalf("ciphertext leaked: %s", text)
	}
	if !strings.Contains(text, "redacted") {
		t.Fatalf("missing redaction marker: %s", text)
	}
}
