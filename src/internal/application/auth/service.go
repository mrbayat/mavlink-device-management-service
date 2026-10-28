package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/port"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/domain/user"
)

// ErrInvalidCredentials is the only authentication failure returned to a caller.
// Its text is safe to show: it does not say whether the username exists.
var ErrInvalidCredentials = errors.New("invalid username or password")

// Result is a successful login. The handler writes the JWTs as cookies.
type Result struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
	SessionID        uuid.UUID
	Role             user.Role
}

// Policy is the login limits supplied by configuration.
type Policy struct {
	MaxPasswordLength int
	FailureThreshold  int
	LockDuration      time.Duration
	AccessTTL         time.Duration
	RefreshTTL        time.Duration
}

// Service checks a password and issues an access token plus a refresh family.
type Service struct {
	users     user.Repository
	tokens    refreshtoken.RefreshTokenRepository
	families  refreshtoken.FamilyRepository
	tx        port.Tx
	hasher    PasswordHasher
	signer    TokenSigner
	policy    Policy
	dummyHash string
	now       func() time.Time
}

// NewService hashes a random dummy password once so unknown users take the same path.
func NewService(
	users user.Repository,
	tokens refreshtoken.RefreshTokenRepository,
	families refreshtoken.FamilyRepository,
	tx port.Tx,
	hasher PasswordHasher,
	signer TokenSigner,
	policy Policy,
) (*Service, error) {
	switch {
	case users == nil || tokens == nil || families == nil:
		return nil, errors.New("login repository is missing")
	case tx == nil || hasher == nil || signer == nil:
		return nil, errors.New("login dependency is missing")
	case policy.MaxPasswordLength < 1 || policy.MaxPasswordLength > 128:
		return nil, errors.New("max password length must be between 1 and 128")
	case policy.FailureThreshold < 1:
		return nil, errors.New("failure threshold must be positive")
	case policy.LockDuration <= 0 || policy.AccessTTL <= 0 || policy.RefreshTTL <= policy.AccessTTL:
		return nil, errors.New("token and lock durations must be positive, and refresh must outlive access")
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, fmt.Errorf("dummy password: %w", err)
	}
	defer clear(secret)
	dummyHash, err := hasher.Hash(string(secret))
	if err != nil {
		return nil, fmt.Errorf("dummy password hash: %w", err)
	}
	return &Service{
		users:     users,
		tokens:    tokens,
		families:  families,
		tx:        tx,
		hasher:    hasher,
		signer:    signer,
		policy:    policy,
		dummyHash: dummyHash,
		now:       func() time.Time { return time.Now().UTC() },
	}, nil
}

// Login authenticates one operator. An unknown user, a wrong password, an
// inactive or locked account all return ErrInvalidCredentials. A wrong
// password records a failure. While the user is already locked, the counter
// is not extended.
func (s *Service) Login(ctx context.Context, username, password string) (Result, error) {
	if err := s.validatePassword(password); err != nil {
		return Result{}, err
	}
	normalized, err := user.NormalizeUsername(username)
	if err != nil {
		return Result{}, err
	}

	account, err := s.users.GetByUsername(ctx, normalized)
	if errors.Is(err, domain.ErrUserNotFound) {
		return Result{}, s.rejectUnknown(password)
	}
	if err != nil {
		return Result{}, fmt.Errorf("read user: %w", err)
	}

	match, err := s.hasher.Compare(account.PasswordHash, password)
	if err != nil {
		return Result{}, fmt.Errorf("compare password: %w", err)
	}

	var (
		result  Result
		authErr error
	)
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		issued, err := s.finishLogin(ctx, account.ID, account.PasswordHash, password, match)
		if errors.Is(err, ErrInvalidCredentials) {
			authErr = err
			return nil
		}
		if err != nil {
			return err
		}
		result = issued
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return result, authErr
}

// finishLogin re-reads the user under the row lock. If password_hash changed
// since the unlocked read, the password is compared again against the locked
// row so a concurrent password change cannot keep an old match. Auth failures
// return ErrInvalidCredentials so the transaction still commits (a wrong
// password must persist). Infrastructure errors abort the transaction.
func (s *Service) finishLogin(ctx context.Context, userID uuid.UUID, seenHash, password string, match bool) (Result, error) {
	current, err := s.users.GetByIDForUpdate(ctx, userID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return Result{}, ErrInvalidCredentials
	}
	if err != nil {
		return Result{}, fmt.Errorf("lock user: %w", err)
	}
	now := s.now()
	passwordMatches := match
	if current.PasswordHash != seenHash {
		passwordMatches, err = s.hasher.Compare(current.PasswordHash, password)
		if err != nil {
			return Result{}, fmt.Errorf("compare password: %w", err)
		}
	}
	if current.IsLocked(now) {
		return Result{}, ErrInvalidCredentials
	}
	if !passwordMatches {
		current.RegisterLoginFailure(now, s.policy.FailureThreshold, s.policy.LockDuration)
		if err := s.users.Update(ctx, current); err != nil {
			return Result{}, fmt.Errorf("record login failure: %w", err)
		}
		return Result{}, ErrInvalidCredentials
	}
	if current.Status != user.StatusActive {
		return Result{}, ErrInvalidCredentials
	}
	current.RegisterLoginSuccess()
	if err := s.users.Update(ctx, current); err != nil {
		return Result{}, fmt.Errorf("record login success: %w", err)
	}
	return s.issue(ctx, current, now)
}

func (s *Service) issue(ctx context.Context, account user.User, now time.Time) (Result, error) {
	sessionID, err := uuid.NewV7()
	if err != nil {
		return Result{}, err
	}
	familyID, err := uuid.NewV7()
	if err != nil {
		return Result{}, err
	}
	accessJTI, err := uuid.NewV7()
	if err != nil {
		return Result{}, err
	}
	refreshJTI, err := uuid.NewV7()
	if err != nil {
		return Result{}, err
	}

	accessExp := now.Add(s.policy.AccessTTL)
	refreshExp := now.Add(s.policy.RefreshTTL)
	access, err := s.sign(TokenUseAccess, account, sessionID, accessJTI, now, accessExp)
	if err != nil {
		return Result{}, err
	}
	refresh, err := s.sign(TokenUseRefresh, account, sessionID, refreshJTI, now, refreshExp)
	if err != nil {
		return Result{}, err
	}

	if err := s.families.Insert(ctx, refreshtoken.TokenFamily{
		FamilyID:  familyID,
		UserID:    account.ID,
		SessionID: sessionID,
		CreatedAt: now,
	}); err != nil {
		return Result{}, fmt.Errorf("insert refresh token family: %w", err)
	}
	row := refreshtoken.NewRefreshToken(refreshtoken.NewRefreshTokenInput{
		TokenHash: hashRefresh(refresh),
		JTI:       refreshJTI,
		UserID:    account.ID,
		SessionID: sessionID,
		Role:      account.Role,
		ExpiresAt: refreshExp,
		Now:       now,
	})
	row.JoinFamily(familyID)
	if err := s.tokens.Insert(ctx, *row); err != nil {
		return Result{}, fmt.Errorf("insert refresh token: %w", err)
	}
	return Result{
		AccessToken:      access,
		RefreshToken:     refresh,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		SessionID:        sessionID,
		Role:             account.Role,
	}, nil
}

func (s *Service) sign(use string, account user.User, sessionID, jti uuid.UUID, now, exp time.Time) (string, error) {
	token, err := s.signer.Sign(TokenClaims{
		Use:       use,
		Subject:   account.ID,
		Role:      account.Role,
		SessionID: sessionID,
		JTI:       jti,
		IssuedAt:  now,
		ExpiresAt: exp,
	})
	if err != nil {
		return "", fmt.Errorf("sign %s token: %w", use, err)
	}
	return token, nil
}

func (s *Service) rejectUnknown(password string) error {
	if _, err := s.hasher.Compare(s.dummyHash, password); err != nil {
		return fmt.Errorf("compare password: %w", err)
	}
	return ErrInvalidCredentials
}

func (s *Service) validatePassword(password string) error {
	if password == "" || len(password) > s.policy.MaxPasswordLength {
		return domain.ErrInvalidPassword
	}
	return nil
}

func hashRefresh(compact string) string {
	sum := sha256.Sum256([]byte(compact))
	return hex.EncodeToString(sum[:])
}
