package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/domain/user"
)

func TestLoginUnknownUser(t *testing.T) {
	h := &fakeHasher{stored: "stored", password: "secret"}
	users := &fakeUsers{}
	svc := newService(t, users, &fakeTokens{}, &fakeFamilies{}, h, &fakeSigner{})
	_, err := svc.Login(context.Background(), "missing", "secret")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("err = %v", err)
	}
	if len(h.compared) != 1 || h.compared[0] != h.dummy {
		t.Fatalf("compare hashes = %v, want dummy %q", h.compared, h.dummy)
	}
}

func TestLoginWrongPasswordRecordsFailure(t *testing.T) {
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	account := activeUser()
	users := &fakeUsers{rows: map[string]user.User{account.Username: account}}
	svc := newServiceAt(t, users, &fakeTokens{}, &fakeFamilies{}, &fakeHasher{stored: "stored", password: "secret"}, &fakeSigner{}, now)
	svc.policy.FailureThreshold = 2
	_, err := svc.Login(context.Background(), "Ada", "nope")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("err = %v", err)
	}
	got := users.rows[account.Username]
	if got.FailedAttempts != 1 {
		t.Fatalf("attempts = %d", got.FailedAttempts)
	}
}

func TestLogin_InactiveWithCorrectPassword(t *testing.T) {
	account := activeUser()
	account.Status = user.StatusInactive
	users := &fakeUsers{rows: map[string]user.User{account.Username: account}}
	signer := &fakeSigner{}
	svc := newService(t, users, &fakeTokens{}, &fakeFamilies{}, &fakeHasher{stored: "stored", password: "secret"}, signer)
	got, err := svc.Login(context.Background(), account.Username, "secret")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("err = %v", err)
	}
	if got.AccessToken != "" || got.RefreshToken != "" || len(signer.signed) != 0 {
		t.Fatalf("tokens issued for inactive user: %+v signed=%d", got, len(signer.signed))
	}
}

func TestLogin_LockedDoesNotExtendCounter(t *testing.T) {
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	until := now.Add(time.Minute)
	account := activeUser()
	account.FailedAttempts = 5
	account.LockedUntil = &until
	users := &fakeUsers{rows: map[string]user.User{account.Username: account}}
	svc := newServiceAt(t, users, &fakeTokens{}, &fakeFamilies{}, &fakeHasher{stored: "stored", password: "secret"}, &fakeSigner{}, now)
	_, err := svc.Login(context.Background(), account.Username, "secret")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("locked: %v", err)
	}
	if users.rows[account.Username].FailedAttempts != 5 {
		t.Fatal("locked counter was extended")
	}
}

func TestLoginSuccessInsertsFamilyAndToken(t *testing.T) {
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	account := activeUser()
	account.FailedAttempts = 3
	users := &fakeUsers{rows: map[string]user.User{account.Username: account}}
	families := &fakeFamilies{}
	tokens := &fakeTokens{}
	signer := &fakeSigner{}
	svc := newServiceAt(t, users, tokens, families, &fakeHasher{stored: "stored", password: "secret"}, signer, now)

	result, err := svc.Login(context.Background(), "  Ada  ", "secret")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if result.Role != user.RoleAdmin || result.SessionID == uuid.Nil {
		t.Fatalf("result = %+v", result)
	}
	if len(signer.signed) != 2 || signer.signed[0].Use != TokenUseAccess || signer.signed[1].Use != TokenUseRefresh {
		t.Fatalf("signed = %+v", signer.signed)
	}
	if signer.signed[0].Role != user.RoleAdmin || signer.signed[0].Subject != account.ID {
		t.Fatalf("access = %+v", signer.signed[0])
	}
	if len(tokens.inserted) != 1 || len(families.inserted) != 1 {
		t.Fatalf("stored tokens %d families %d", len(tokens.inserted), len(families.inserted))
	}
	sum := sha256.Sum256([]byte(result.RefreshToken))
	if tokens.inserted[0].TokenHash != hex.EncodeToString(sum[:]) || tokens.inserted[0].Generation != 0 {
		t.Fatalf("stored = %+v", tokens.inserted[0])
	}
	if tokens.inserted[0].FamilyID == nil || *tokens.inserted[0].FamilyID != families.inserted[0].FamilyID {
		t.Fatal("family not joined")
	}
	got := users.rows[account.Username]
	if got.FailedAttempts != 0 {
		t.Fatal("success did not clear failures")
	}
	if got.LastLogin == nil || !got.LastLogin.Equal(now) {
		t.Fatalf("last_login=%v want %v", got.LastLogin, now)
	}
}

func TestLoginRejectsEmptyPassword(t *testing.T) {
	svc := newService(t, &fakeUsers{}, &fakeTokens{}, &fakeFamilies{}, &fakeHasher{stored: "stored", password: "secret"}, &fakeSigner{})
	_, err := svc.Login(context.Background(), "ada", "")
	if !errors.Is(err, domain.ErrInvalidPassword) {
		t.Fatalf("err = %v", err)
	}
}

func TestLoginRecomparesWhenHashChangesUnderLock(t *testing.T) {
	account := activeUser()
	locked := account
	locked.PasswordHash = "rotated"
	users := &hashFlipUsers{unlocked: account, locked: locked}
	hasher := &fakeHasher{stored: "stored", password: "secret"}
	signer := &fakeSigner{}
	svc := newService(t, nil, &fakeTokens{}, &fakeFamilies{}, hasher, signer)
	svc.users = users

	_, err := svc.Login(context.Background(), account.Username, "secret")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("err = %v", err)
	}
	if len(signer.signed) != 0 {
		t.Fatal("tokens issued after password rotation")
	}
	if len(hasher.compared) < 2 || hasher.compared[0] != "stored" || hasher.compared[1] != "rotated" {
		t.Fatalf("compared = %v", hasher.compared)
	}
	if users.locked.FailedAttempts != 1 {
		t.Fatalf("attempts = %d", users.locked.FailedAttempts)
	}
}

func activeUser() user.User {
	return user.User{
		ID:           uuid.MustParse("01900000-0000-7000-8000-000000000010"),
		Username:     "ada",
		PasswordHash: "stored",
		Fullname:     "Ada",
		Role:         user.RoleAdmin,
		Status:       user.StatusActive,
	}
}

func newService(t *testing.T, users *fakeUsers, tokens *fakeTokens, families *fakeFamilies, h *fakeHasher, signer *fakeSigner) *Service {
	t.Helper()
	return newServiceAt(t, users, tokens, families, h, signer, time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC))
}

func newServiceAt(t *testing.T, users *fakeUsers, tokens *fakeTokens, families *fakeFamilies, h *fakeHasher, signer *fakeSigner, now time.Time) *Service {
	t.Helper()
	svc, err := NewService(users, tokens, families, fakeTx{}, h, signer, Policy{
		MaxPasswordLength: 128,
		FailureThreshold:  5,
		LockDuration:      15 * time.Minute,
		AccessTTL:         15 * time.Minute,
		RefreshTTL:        7 * 24 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	svc.now = func() time.Time { return now }
	h.dummy = svc.dummyHash
	return svc
}

type fakeTx struct{}

func (fakeTx) WithTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
func (fakeTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeUsers struct {
	rows map[string]user.User
}

func (f *fakeUsers) Insert(context.Context, user.User) error { return nil }
func (f *fakeUsers) GetByID(_ context.Context, id uuid.UUID) (user.User, error) {
	for _, u := range f.rows {
		if u.ID == id {
			return u, nil
		}
	}
	return user.User{}, domain.ErrUserNotFound
}
func (f *fakeUsers) GetByUsername(_ context.Context, username string) (user.User, error) {
	u, ok := f.rows[username]
	if !ok {
		return user.User{}, domain.ErrUserNotFound
	}
	return u, nil
}
func (f *fakeUsers) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (user.User, error) {
	return f.GetByID(ctx, id)
}
func (f *fakeUsers) Update(_ context.Context, u user.User) error {
	f.rows[u.Username] = u
	return nil
}
func (f *fakeUsers) List(context.Context, user.ListFilter) ([]user.User, int, error) { return nil, 0, nil }
func (f *fakeUsers) TouchLastActivity(context.Context, uuid.UUID, time.Time) error    { return nil }
func (f *fakeUsers) TouchLastLogout(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *fakeUsers) SetPresence(context.Context, uuid.UUID, bool, time.Time) error { return nil }

// hashFlipUsers returns one hash before the row lock and another after, so
// Login must re-compare instead of trusting the unlocked match.
type hashFlipUsers struct {
	unlocked user.User
	locked   user.User
}

func (f *hashFlipUsers) Insert(context.Context, user.User) error { return nil }
func (f *hashFlipUsers) GetByID(context.Context, uuid.UUID) (user.User, error) {
	return f.locked, nil
}
func (f *hashFlipUsers) GetByUsername(context.Context, string) (user.User, error) {
	return f.unlocked, nil
}
func (f *hashFlipUsers) GetByIDForUpdate(context.Context, uuid.UUID) (user.User, error) {
	return f.locked, nil
}
func (f *hashFlipUsers) Update(_ context.Context, u user.User) error {
	f.locked = u
	return nil
}
func (f *hashFlipUsers) List(context.Context, user.ListFilter) ([]user.User, int, error) {
	return nil, 0, nil
}
func (f *hashFlipUsers) TouchLastActivity(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (f *hashFlipUsers) TouchLastLogout(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *hashFlipUsers) SetPresence(context.Context, uuid.UUID, bool, time.Time) error { return nil }

type fakeTokens struct {
	inserted []refreshtoken.RefreshToken
}

func (f *fakeTokens) GetByJTIForUpdate(context.Context, uuid.UUID) (refreshtoken.RefreshToken, error) {
	return refreshtoken.RefreshToken{}, refreshtoken.ErrRefreshTokenNotFound
}
func (f *fakeTokens) HeadGeneration(context.Context, uuid.UUID) (int, error) { return 0, nil }
func (f *fakeTokens) Insert(_ context.Context, token refreshtoken.RefreshToken) error {
	f.inserted = append(f.inserted, token)
	return nil
}
func (f *fakeTokens) Supersede(context.Context, string, time.Time, uuid.UUID, []byte, string) error {
	return nil
}
func (f *fakeTokens) RevokeActiveByFamily(context.Context, uuid.UUID, time.Time) error { return nil }

type fakeFamilies struct {
	inserted []refreshtoken.TokenFamily
}

func (f *fakeFamilies) Insert(_ context.Context, family refreshtoken.TokenFamily) error {
	f.inserted = append(f.inserted, family)
	return nil
}
func (f *fakeFamilies) Get(context.Context, uuid.UUID) (refreshtoken.TokenFamily, error) {
	return refreshtoken.TokenFamily{}, refreshtoken.ErrFamilyNotFound
}
func (f *fakeFamilies) IncrementAbuse(context.Context, uuid.UUID) (int, error) { return 0, nil }
func (f *fakeFamilies) ResetAbuse(context.Context, uuid.UUID) error            { return nil }
func (f *fakeFamilies) ExistsByUserAndSession(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}
func (f *fakeFamilies) Revoke(context.Context, uuid.UUID, time.Time, string) error { return nil }
func (f *fakeFamilies) RevokeAllByUserID(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (f *fakeFamilies) RevokeAllForDisabledAccount(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (f *fakeFamilies) RevokeByUserAndSession(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}

type fakeHasher struct {
	stored   string
	password string
	dummy    string
	compared []string
}

func (h *fakeHasher) Hash(password string) (string, error) {
	return "dummy-" + password[:4], nil
}
func (h *fakeHasher) Compare(hash, password string) (bool, error) {
	h.compared = append(h.compared, hash)
	if hash == h.stored {
		return password == h.password, nil
	}
	return false, nil
}

type fakeSigner struct {
	signed []TokenClaims
}

func (s *fakeSigner) Sign(claims TokenClaims) (string, error) {
	s.signed = append(s.signed, claims)
	return claims.Use + "." + claims.JTI.String(), nil
}
