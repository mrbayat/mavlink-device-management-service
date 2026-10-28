package refresh

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/port"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/domain/user"
)

const (
	replayLookupAttempts = 3
	replayLookupDelay    = 10 * time.Millisecond
	replaySaveAttempts   = 2
	replaySaveDelay      = 10 * time.Millisecond
)

// FamilyPolicy is what the rotation chain is allowed to conclude. With Enabled
// false the chain is still recorded, but theft detection stays off.
type FamilyPolicy struct {
	Enabled        bool
	MaxAge         time.Duration
	AbuseThreshold int
}

// ReplayCache is the fast path for a successor. Failure here is not a dead session.
type ReplayCache interface {
	Get(ctx context.Context, jti uuid.UUID) (string, bool, error)
	Save(ctx context.Context, jti uuid.UUID, refreshToken string, ttl time.Duration) error
}

// SuccessorCipher seals the next refresh token onto the superseded row.
// AAD is the presented token hash.
type SuccessorCipher interface {
	KeyID() string
	Encrypt(plaintext string, aad []byte) ([]byte, error)
	Decrypt(ciphertext []byte, keyID string, aad []byte) (string, error)
}

// Result is a successful refresh. The handler writes the JWTs as cookies.
type Result struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
	SessionID        uuid.UUID
	Role             user.Role
}

// Policy is the refresh limits supplied by configuration.
type Policy struct {
	AccessTTL      time.Duration
	RefreshTTL     time.Duration
	ReplayTTL      time.Duration
	GraceWindow    time.Duration
	Family         FamilyPolicy
	SessionBinding refreshtoken.SessionBindingMode
}

// Service rotates one refresh token and, inside the grace window, serves the
// successor that rotation already issued.
type Service struct {
	codec     auth.TokenCodec
	tokens    refreshtoken.RefreshTokenRepository
	families  refreshtoken.FamilyRepository
	tx        port.Tx
	replay    ReplayCache
	successor SuccessorCipher
	policy    Policy
	now       func() time.Time
}

// NewService wires rotation. Durations and family policy must already be valid.
func NewService(
	codec auth.TokenCodec,
	tokens refreshtoken.RefreshTokenRepository,
	families refreshtoken.FamilyRepository,
	tx port.Tx,
	replay ReplayCache,
	successor SuccessorCipher,
	policy Policy,
) (*Service, error) {
	switch {
	case codec == nil || tokens == nil || families == nil || tx == nil || replay == nil || successor == nil:
		return nil, errors.New("refresh dependency is missing")
	case policy.AccessTTL <= 0 || policy.RefreshTTL <= policy.AccessTTL || policy.ReplayTTL <= 0 || policy.GraceWindow <= 0 || policy.GraceWindow > policy.ReplayTTL:
		return nil, errors.New("refresh durations are invalid")
	case policy.Family.Enabled && (policy.Family.MaxAge <= 0 || policy.Family.AbuseThreshold < 2):
		return nil, errors.New("refresh family policy is invalid")
	}
	return &Service{
		codec:     codec,
		tokens:    tokens,
		families:  families,
		tx:        tx,
		replay:    replay,
		successor: successor,
		policy:    policy,
		now:       func() time.Time { return time.Now().UTC() },
	}, nil
}

// Refresh classifies the presented token and rotates it when it is still live.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (Result, error) {
	claims, tokenHash, err := s.validatePresented(refreshToken)
	if err != nil {
		return Result{}, err
	}

	now := s.now()
	minted, newRecord, err := s.mintRefresh(claims, now)
	if err != nil {
		return Result{}, unavailable(err)
	}
	successorEnc, err := s.successor.Encrypt(minted, []byte(tokenHash))
	if err != nil {
		return Result{}, unavailable(err)
	}

	decision, err := s.applyPresented(ctx, claims, tokenHash, newRecord, successorEnc, now)
	if err != nil {
		if _, _, ok := refreshtoken.ErrorCode(err); ok {
			return Result{}, err
		}
		return Result{}, unavailable(err)
	}
	s.recordVerdict(claims, decision.verdict)
	if decision.err != nil {
		return Result{}, decision.err
	}

	switch decision.outcome {
	case refreshtoken.OutcomeRotated:
		s.saveReplay(ctx, claims.JTI, minted, claims.Subject, claims.SessionID)
		return s.pair(claims, minted, newRecord.ExpiresAt, now)
	case refreshtoken.OutcomeGrace, refreshtoken.OutcomeLegacyGrace:
		return s.serveExistingSuccessor(ctx, claims, &decision.oldRow, decision.outcome, now)
	default:
		slog.Warn("refresh presented outside grace window",
			"user_id", claims.Subject.String(),
			"session_id", claims.SessionID.String(),
			"jti", claims.JTI.String())
		return Result{}, refreshtoken.ErrRefreshTokenStale
	}
}

type familyVerdict struct {
	headGap         int
	revoked         bool
	reason          string
	adopted         bool
	sessionMismatch bool
}

type presentedDecision struct {
	outcome refreshtoken.Outcome
	oldRow  refreshtoken.RefreshToken
	verdict familyVerdict
	err     error
}

// applyPresented locks the token row first, then the family, then classifies.
func (s *Service) applyPresented(
	ctx context.Context,
	claims auth.TokenClaims,
	tokenHash string,
	newRecord *refreshtoken.RefreshToken,
	successorEnc []byte,
	now time.Time,
) (presentedDecision, error) {
	var decided presentedDecision
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		row, err := s.tokens.GetByJTIForUpdate(ctx, claims.JTI)
		if errors.Is(err, refreshtoken.ErrRefreshTokenNotFound) {
			slog.Warn("refresh token not found", "user_id", claims.Subject.String(), "jti", claims.JTI.String())
			decided.err = refreshtoken.ErrRefreshTokenNotFound
			return nil
		}
		if err != nil {
			return err
		}
		decided.oldRow = row

		family, head, err := s.readFamily(ctx, &row)
		if err != nil {
			return err
		}
		classified := refreshtoken.ClassifyPresentedToken(refreshtoken.ClassifyInput{
			Row:            &row,
			PresentedHash:  tokenHash,
			Now:            now,
			GraceWindow:    s.policy.GraceWindow,
			Family:         family,
			HeadGeneration: head,
			FamilyMaxAge:   s.policy.Family.MaxAge,
			AbuseThreshold: s.policy.Family.AbuseThreshold,
			PolicyFamily:   s.policy.Family.Enabled,
			ClaimSessionID: claims.SessionID,
			ClaimRole:      claims.Role,
			SessionBinding: s.policy.SessionBinding,
		})
		decided.outcome = classified.Outcome
		decided.verdict = familyVerdict{headGap: head - row.Generation, sessionMismatch: classified.SessionMismatch}
		decided.err = classified.Err
		if err := s.applyFamilyDecision(ctx, &row, classified, &decided.verdict, now); err != nil {
			return err
		}
		if decided.err != nil || decided.outcome != refreshtoken.OutcomeRotated {
			return nil
		}

		newRecord.AsSuccessorOf(&row)
		if newRecord.FamilyID == nil {
			familyID, err := s.adoptFamily(ctx, &row, now)
			if err != nil {
				return err
			}
			newRecord.JoinFamily(familyID)
			decided.verdict.adopted = true
		}
		if err := s.tokens.Insert(ctx, *newRecord); err != nil {
			return fmt.Errorf("persist refresh token: %w", err)
		}
		if err := s.tokens.Supersede(ctx, row.TokenHash, now, newRecord.JTI, successorEnc, s.successor.KeyID()); err != nil {
			return err
		}
		if row.FamilyID != nil && s.policy.Family.Enabled {
			return s.families.ResetAbuse(ctx, *row.FamilyID)
		}
		return nil
	})
	return decided, err
}

func (s *Service) readFamily(ctx context.Context, row *refreshtoken.RefreshToken) (*refreshtoken.TokenFamily, int, error) {
	if row.FamilyID == nil {
		return nil, 0, nil
	}
	head, err := s.tokens.HeadGeneration(ctx, *row.FamilyID)
	if err != nil {
		return nil, 0, err
	}
	if !s.policy.Family.Enabled {
		return nil, head, nil
	}
	family, err := s.families.Get(ctx, *row.FamilyID)
	if err != nil {
		return nil, 0, err
	}
	return &family, head, nil
}

func (s *Service) applyFamilyDecision(ctx context.Context, row *refreshtoken.RefreshToken, decision refreshtoken.Decision, verdict *familyVerdict, now time.Time) error {
	if row.FamilyID == nil || (!decision.RevokeFamily && !decision.BumpAbuse) {
		return nil
	}
	revoke, reason := decision.RevokeFamily, decision.RevokeReason
	if decision.BumpAbuse {
		count, err := s.families.IncrementAbuse(ctx, *row.FamilyID)
		if err != nil {
			return err
		}
		if !revoke && count >= s.policy.Family.AbuseThreshold {
			revoke, reason = true, refreshtoken.RevokeReasonAbuseThreshold
		}
	}
	if revoke {
		if err := s.tokens.RevokeActiveByFamily(ctx, *row.FamilyID, now); err != nil {
			return err
		}
		if err := s.families.Revoke(ctx, *row.FamilyID, now, reason); err != nil {
			return err
		}
		verdict.revoked = true
		verdict.reason = reason
	}
	return nil
}

func (s *Service) adoptFamily(ctx context.Context, row *refreshtoken.RefreshToken, now time.Time) (uuid.UUID, error) {
	familyID, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	if err := s.families.Insert(ctx, refreshtoken.TokenFamily{
		FamilyID:  familyID,
		UserID:    row.UserID,
		SessionID: row.SessionID,
		CreatedAt: now,
	}); err != nil {
		return uuid.Nil, fmt.Errorf("persist adopted token family: %w", err)
	}
	return familyID, nil
}

func (s *Service) recordVerdict(claims auth.TokenClaims, v familyVerdict) {
	if v.sessionMismatch {
		slog.Warn("refresh token session mismatch",
			"mode", string(s.policy.SessionBinding),
			"user_id", claims.Subject.String(),
			"claim_session_id", claims.SessionID.String(),
			"jti", claims.JTI.String())
	}
	if v.adopted {
		slog.Info("refresh chain adopted a token family",
			"user_id", claims.Subject.String(),
			"session_id", claims.SessionID.String())
	}
	if v.revoked {
		slog.Warn("refresh token family revoked",
			"user_id", claims.Subject.String(),
			"session_id", claims.SessionID.String(),
			"jti", claims.JTI.String(),
			"reason", v.reason,
			"head_gap", v.headGap)
	}
}

func (s *Service) validatePresented(refreshToken string) (auth.TokenClaims, string, error) {
	if refreshToken == "" {
		return auth.TokenClaims{}, "", refreshtoken.ErrRefreshTokenMissing
	}
	claims, err := s.codec.ParseRefresh(refreshToken, s.now())
	if err != nil || claims.JTI == uuid.Nil {
		slog.Warn("refresh token invalid")
		return auth.TokenClaims{}, "", refreshtoken.ErrRefreshTokenInvalid
	}
	return claims, hashToken(refreshToken), nil
}

func (s *Service) serveExistingSuccessor(ctx context.Context, claims auth.TokenClaims, oldRow *refreshtoken.RefreshToken, outcome refreshtoken.Outcome, now time.Time) (Result, error) {
	if cached, found := s.lookupReplay(ctx, claims.JTI, claims.Subject, claims.SessionID); found {
		return s.pairSuccessor(claims, cached, now)
	}
	if len(oldRow.SuccessorTokenEnc) > 0 {
		plaintext, err := s.successor.Decrypt(oldRow.SuccessorTokenEnc, oldRow.SuccessorKeyID, []byte(oldRow.TokenHash))
		if err != nil {
			slog.Warn("successor decrypt failed", "user_id", claims.Subject.String(), "jti", claims.JTI.String())
		} else {
			return s.pairSuccessor(claims, plaintext, now)
		}
	}
	if outcome == refreshtoken.OutcomeLegacyGrace {
		slog.Warn("refresh token revoked without successor", "user_id", claims.Subject.String(), "jti", claims.JTI.String())
		return Result{}, refreshtoken.ErrRefreshTokenNotFound
	}
	return Result{}, refreshtoken.ErrRefreshTokenStale
}

func (s *Service) pairSuccessor(claims auth.TokenClaims, token string, now time.Time) (Result, error) {
	parsed, err := s.codec.ParseRefresh(token, now)
	if err != nil {
		return Result{}, refreshtoken.ErrRefreshTokenStale
	}
	return s.pair(claims, token, parsed.ExpiresAt, now)
}

func (s *Service) lookupReplay(ctx context.Context, jti, userID, sessionID uuid.UUID) (string, bool) {
	for attempt := 1; attempt <= replayLookupAttempts; attempt++ {
		cached, found, err := s.replay.Get(ctx, jti)
		if err != nil {
			slog.Error("refresh replay cache lookup failed",
				"error", err.Error(),
				"user_id", userID.String(),
				"session_id", sessionID.String(),
				"jti", jti.String())
			return "", false
		}
		if found {
			return cached, true
		}
		if attempt == replayLookupAttempts || !sleepCtx(ctx, replayLookupDelay) {
			break
		}
	}
	return "", false
}

func (s *Service) saveReplay(ctx context.Context, jti uuid.UUID, refreshToken string, userID, sessionID uuid.UUID) {
	var err error
	for attempt := 1; attempt <= replaySaveAttempts; attempt++ {
		if err = s.replay.Save(ctx, jti, refreshToken, s.policy.ReplayTTL); err == nil {
			return
		}
		if attempt == replaySaveAttempts || !sleepCtx(ctx, replaySaveDelay) {
			break
		}
	}
	slog.Error("failed to store refresh replay cache",
		"error", err.Error(),
		"user_id", userID.String(),
		"session_id", sessionID.String(),
		"jti", jti.String())
}

func (s *Service) pair(claims auth.TokenClaims, refreshToken string, refreshExp, now time.Time) (Result, error) {
	accessJTI, err := uuid.NewV7()
	if err != nil {
		return Result{}, unavailable(err)
	}
	accessExp := now.Add(s.policy.AccessTTL)
	access, err := s.codec.Sign(auth.TokenClaims{
		Use:       auth.TokenUseAccess,
		Subject:   claims.Subject,
		Role:      claims.Role,
		SessionID: claims.SessionID,
		JTI:       accessJTI,
		IssuedAt:  now,
		ExpiresAt: accessExp,
	})
	if err != nil {
		return Result{}, unavailable(err)
	}
	return Result{
		AccessToken:      access,
		RefreshToken:     refreshToken,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		SessionID:        claims.SessionID,
		Role:             claims.Role,
	}, nil
}

func (s *Service) mintRefresh(claims auth.TokenClaims, now time.Time) (string, *refreshtoken.RefreshToken, error) {
	jti, err := uuid.NewV7()
	if err != nil {
		return "", nil, err
	}
	expires := now.Add(s.policy.RefreshTTL)
	token, err := s.codec.Sign(auth.TokenClaims{
		Use:       auth.TokenUseRefresh,
		Subject:   claims.Subject,
		Role:      claims.Role,
		SessionID: claims.SessionID,
		JTI:       jti,
		IssuedAt:  now,
		ExpiresAt: expires,
	})
	if err != nil {
		return "", nil, err
	}
	row := refreshtoken.NewRefreshToken(refreshtoken.NewRefreshTokenInput{
		TokenHash: hashToken(token),
		JTI:       jti,
		UserID:    claims.Subject,
		SessionID: claims.SessionID,
		Role:      claims.Role,
		ExpiresAt: expires,
		Now:       now,
	})
	return token, row, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func unavailable(err error) error {
	return fmt.Errorf("%w: %w", refreshtoken.ErrRefreshTemporarilyUnavailable, err)
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
