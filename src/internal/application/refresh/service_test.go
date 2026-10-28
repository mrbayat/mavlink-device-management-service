package refresh

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/domain/user"
)

const presented = "presented-refresh"

var (
	userID    = uuid.MustParse("01900000-0000-7000-8000-000000000001")
	sessionID = uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	jti       = uuid.MustParse("01900000-0000-7000-8000-0000000000cc")
	familyID  = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	fixedNow  = time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
)

func TestRefreshRejectsAMissingToken(t *testing.T) {
	svc := newRefresh(t, &fakeTokens{}, &fakeFamilies{}, &fakeReplay{}, &fakeCipher{})
	_, err := svc.Refresh(context.Background(), "")
	if !errors.Is(err, refreshtoken.ErrRefreshTokenMissing) {
		t.Fatalf("error = %v", err)
	}
}

func TestRefreshRejectsAnUnreadableToken(t *testing.T) {
	svc := newRefresh(t, &fakeTokens{}, &fakeFamilies{}, &fakeReplay{}, &fakeCipher{})
	_, err := svc.Refresh(context.Background(), "not-a-token")
	if !errors.Is(err, refreshtoken.ErrRefreshTokenInvalid) {
		t.Fatalf("error = %v", err)
	}
}

func TestRefreshNotFound(t *testing.T) {
	tokens := &fakeTokens{missing: true}
	svc := newRefresh(t, tokens, &fakeFamilies{}, &fakeReplay{}, &fakeCipher{})
	_, err := svc.Refresh(context.Background(), presented)
	if !errors.Is(err, refreshtoken.ErrRefreshTokenNotFound) || tokens.inserted != nil {
		t.Fatalf("error %v inserted %v", err, tokens.inserted != nil)
	}
}

func TestRefreshExpiredDoesNotRotate(t *testing.T) {
	tokens := &fakeTokens{row: liveRow()}
	tokens.row.ExpiresAt = fixedNow.Add(-time.Minute)
	svc := newRefresh(t, tokens, &fakeFamilies{}, &fakeReplay{}, &fakeCipher{})
	_, err := svc.Refresh(context.Background(), presented)
	if !errors.Is(err, refreshtoken.ErrRefreshTokenExpired) || tokens.inserted != nil {
		t.Fatalf("error %v", err)
	}
}

func TestRefreshRotatesAndRemembersTheSuccessor(t *testing.T) {
	row := liveRow()
	row.FamilyID = &familyID
	tokens := &fakeTokens{row: row, head: 0}
	families := &fakeFamilies{family: refreshtoken.TokenFamily{FamilyID: familyID, CreatedAt: fixedNow.Add(-time.Hour)}}
	replay := &fakeReplay{}
	cipher := &fakeCipher{}
	svc := newRefresh(t, tokens, families, replay, cipher)
	got, err := svc.Refresh(context.Background(), presented)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if tokens.inserted == nil || tokens.inserted.Generation != 1 || tokens.inserted.FamilyID == nil || *tokens.inserted.FamilyID != familyID {
		t.Fatalf("inserted = %+v", tokens.inserted)
	}
	if tokens.supersededHash != row.TokenHash || len(tokens.successor) == 0 || !families.reset {
		t.Fatalf("supersede %q reset %v", tokens.supersededHash, families.reset)
	}
	if replay.saved[jti] != got.RefreshToken || got.SessionID != sessionID {
		t.Fatalf("replay or session mismatch")
	}
	if cipher.aad != hexHash(presented) {
		t.Fatal("successor was not bound to the presented hash")
	}
}

func TestRefreshGraceServesTheDurableSuccessor(t *testing.T) {
	row := liveRow()
	row.IsActive = false
	at := fixedNow.Add(-time.Second)
	row.RevokedAt = &at
	row.SupersededAt = &at
	row.SuccessorTokenEnc = []byte("sealed")
	row.SuccessorKeyID = "v1"
	tokens := &fakeTokens{row: row}
	cipher := &fakeCipher{plain: "successor-refresh"}
	svc := newRefresh(t, tokens, &fakeFamilies{}, &fakeReplay{}, cipher)
	got, err := svc.Refresh(context.Background(), presented)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if got.RefreshToken != "successor-refresh" || tokens.inserted != nil {
		t.Fatalf("token %q inserted %v", got.RefreshToken, tokens.inserted != nil)
	}
}

func TestRefreshHeadGapRevokesTheFamily(t *testing.T) {
	row := liveRow()
	row.IsActive = false
	old := fixedNow.Add(-169 * time.Hour)
	row.RevokedAt = &old
	row.SupersededAt = &old
	row.Generation = 0
	row.FamilyID = &familyID
	tokens := &fakeTokens{row: row, head: 2}
	families := &fakeFamilies{family: refreshtoken.TokenFamily{FamilyID: familyID, CreatedAt: fixedNow.Add(-time.Hour)}}
	svc := newRefresh(t, tokens, families, &fakeReplay{}, &fakeCipher{})
	_, err := svc.Refresh(context.Background(), presented)
	if !errors.Is(err, refreshtoken.ErrRefreshTokenReuseDetected) {
		t.Fatalf("error = %v", err)
	}
	if families.reason != refreshtoken.RevokeReasonHeadGap || !tokens.revoked || tokens.inserted != nil {
		t.Fatalf("reason %q revoked %v", families.reason, tokens.revoked)
	}
}

func TestRefreshAbuseReachesThreshold(t *testing.T) {
	row := liveRow()
	row.IsActive = false
	old := fixedNow.Add(-169 * time.Hour)
	row.RevokedAt = &old
	row.SupersededAt = &old
	row.Generation = 1
	row.FamilyID = &familyID
	tokens := &fakeTokens{row: row, head: 1}
	families := &fakeFamilies{
		family:    refreshtoken.TokenFamily{FamilyID: familyID, CreatedAt: fixedNow.Add(-time.Hour), AbuseCount: 2},
		nextAbuse: 3,
	}
	svc := newRefresh(t, tokens, families, &fakeReplay{}, &fakeCipher{})
	_, err := svc.Refresh(context.Background(), presented)
	if !errors.Is(err, refreshtoken.ErrRefreshTokenReuseDetected) {
		t.Fatalf("error = %v", err)
	}
	if families.reason != refreshtoken.RevokeReasonAbuseThreshold || !tokens.revoked || !families.bumped {
		t.Fatalf("reason %q revoked %v bumped %v", families.reason, tokens.revoked, families.bumped)
	}
}

func newRefresh(t *testing.T, tokens *fakeTokens, families *fakeFamilies, replay *fakeReplay, cipher *fakeCipher) *Service {
	t.Helper()
	svc, err := NewService(
		&memCodec{}, tokens, families, passTx{}, replay, cipher,
		Policy{
			AccessTTL:      15 * time.Minute,
			RefreshTTL:     168 * time.Hour,
			ReplayTTL:      168 * time.Hour,
			GraceWindow:    168 * time.Hour,
			Family:         FamilyPolicy{Enabled: true, MaxAge: 4320 * time.Hour, AbuseThreshold: 3},
			SessionBinding: refreshtoken.SessionBindingEnforce,
		},
	)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	svc.now = func() time.Time { return fixedNow }
	return svc
}

func liveRow() refreshtoken.RefreshToken {
	return refreshtoken.RefreshToken{
		TokenHash: hexHash(presented),
		JTI:       jti,
		UserID:    userID,
		SessionID: sessionID,
		Role:      user.RoleAdmin,
		ExpiresAt: fixedNow.Add(time.Hour),
		IsActive:  true,
	}
}

func claimsOf(token string) auth.TokenClaims {
	c := auth.TokenClaims{
		Use:       auth.TokenUseRefresh,
		Subject:   userID,
		Role:      user.RoleAdmin,
		SessionID: sessionID,
		JTI:       jti,
		IssuedAt:  fixedNow.Add(-time.Minute),
		ExpiresAt: fixedNow.Add(168 * time.Hour),
	}
	if token == "successor-refresh" {
		c.JTI = uuid.MustParse("01900000-0000-7000-8000-0000000000dd")
	}
	return c
}

func hexHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type passTx struct{}

func (passTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (passTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memCodec struct{}

func (memCodec) Sign(claims auth.TokenClaims) (string, error) {
	return claims.Use + ":" + claims.JTI.String(), nil
}
func (memCodec) ParseRefresh(compact string, _ time.Time) (auth.TokenClaims, error) {
	if compact == presented || compact == "successor-refresh" {
		return claimsOf(compact), nil
	}
	return auth.TokenClaims{}, errors.New("invalid token")
}
func (memCodec) ParseAccess(string, time.Time) (auth.TokenClaims, error) {
	return auth.TokenClaims{}, errors.New("not access")
}

type fakeTokens struct {
	row            refreshtoken.RefreshToken
	missing        bool
	head           int
	inserted       *refreshtoken.RefreshToken
	supersededHash string
	successor      []byte
	revoked        bool
}

func (f *fakeTokens) GetByJTIForUpdate(context.Context, uuid.UUID) (refreshtoken.RefreshToken, error) {
	if f.missing {
		return refreshtoken.RefreshToken{}, refreshtoken.ErrRefreshTokenNotFound
	}
	return f.row, nil
}
func (f *fakeTokens) HeadGeneration(context.Context, uuid.UUID) (int, error) { return f.head, nil }
func (f *fakeTokens) Insert(_ context.Context, token refreshtoken.RefreshToken) error {
	f.inserted = &token
	return nil
}
func (f *fakeTokens) Supersede(_ context.Context, oldTokenHash string, _ time.Time, _ uuid.UUID, successor []byte, _ string) error {
	f.supersededHash = oldTokenHash
	f.successor = successor
	return nil
}
func (f *fakeTokens) RevokeActiveByFamily(context.Context, uuid.UUID, time.Time) error {
	f.revoked = true
	return nil
}

type fakeFamilies struct {
	family    refreshtoken.TokenFamily
	reset     bool
	reason    string
	bumped    bool
	nextAbuse int
}

func (f *fakeFamilies) Insert(context.Context, refreshtoken.TokenFamily) error { return nil }
func (f *fakeFamilies) Get(context.Context, uuid.UUID) (refreshtoken.TokenFamily, error) {
	return f.family, nil
}
func (f *fakeFamilies) IncrementAbuse(context.Context, uuid.UUID) (int, error) {
	f.bumped = true
	if f.nextAbuse == 0 {
		return f.family.AbuseCount + 1, nil
	}
	return f.nextAbuse, nil
}
func (f *fakeFamilies) ResetAbuse(context.Context, uuid.UUID) error {
	f.reset = true
	return nil
}
func (f *fakeFamilies) ExistsByUserAndSession(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}
func (f *fakeFamilies) Revoke(_ context.Context, _ uuid.UUID, _ time.Time, reason string) error {
	f.reason = reason
	return nil
}
func (f *fakeFamilies) RevokeAllByUserID(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *fakeFamilies) RevokeAllForDisabledAccount(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (f *fakeFamilies) RevokeByUserAndSession(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}

type fakeReplay struct{ saved map[uuid.UUID]string }

func (f *fakeReplay) Get(context.Context, uuid.UUID) (string, bool, error) { return "", false, nil }
func (f *fakeReplay) Save(_ context.Context, jti uuid.UUID, token string, _ time.Duration) error {
	if f.saved == nil {
		f.saved = map[uuid.UUID]string{}
	}
	f.saved[jti] = token
	return nil
}

type fakeCipher struct {
	plain string
	aad   string
}

func (fakeCipher) KeyID() string { return "v1" }
func (c *fakeCipher) Encrypt(plaintext string, aad []byte) ([]byte, error) {
	c.aad = string(aad)
	return []byte("sealed:" + plaintext), nil
}
func (c *fakeCipher) Decrypt([]byte, string, []byte) (string, error) {
	if c.plain == "" {
		return "", errors.New("sealed")
	}
	return c.plain, nil
}
