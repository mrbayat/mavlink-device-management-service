package refreshtoken

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/user"
)

var classifyNow = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

const (
	classifyGrace  = 30 * time.Second
	familyMaxAge   = 180 * 24 * time.Hour
	abuseThreshold = 3
)

var (
	testJTI     = uuid.MustParse("0193b000-0000-7000-8000-000000000001")
	testUserID  = uuid.MustParse("0193b000-0000-7000-8000-000000000002")
	testSession = uuid.MustParse("0193b000-0000-7000-8000-000000000003")
	testFamily  = uuid.MustParse("0193b000-0000-7000-8000-000000000004")
	otherSess   = uuid.MustParse("0193b000-0000-7000-8000-000000000005")
)

func liveRow() *RefreshToken {
	return &RefreshToken{
		TokenHash: "hash",
		JTI:       testJTI,
		UserID:    testUserID,
		SessionID: testSession,
		Role:      user.RoleAdmin,
		ExpiresAt: classifyNow.Add(time.Hour),
		IsActive:  true,
	}
}

func liveFamily() *TokenFamily {
	return &TokenFamily{
		FamilyID:  testFamily,
		UserID:    testUserID,
		SessionID: testSession,
		CreatedAt: classifyNow.Add(-time.Hour),
	}
}

func staleRow(generation int) *RefreshToken {
	row := liveRow()
	row.IsActive = false
	row.Generation = generation
	at := classifyNow.Add(-classifyGrace - time.Minute)
	row.RevokedAt = &at
	row.SupersededAt = &at
	id := testFamily
	row.FamilyID = &id
	return row
}

func classify(row *RefreshToken, presented string, family *TokenFamily, head int, policy bool) Decision {
	return ClassifyPresentedToken(ClassifyInput{
		Row:            row,
		PresentedHash:  presented,
		Now:            classifyNow,
		GraceWindow:    classifyGrace,
		Family:         family,
		HeadGeneration: head,
		FamilyMaxAge:   familyMaxAge,
		AbuseThreshold: abuseThreshold,
		PolicyFamily:   policy,
	})
}

func TestClassify_HashMismatchOutranksEverything(t *testing.T) {
	revoked := liveFamily()
	at := classifyNow.Add(-time.Minute)
	revoked.RevokedAt = &at
	row := liveRow()
	row.Role = user.RoleSuperadmin
	familyID := testFamily
	row.FamilyID = &familyID

	got := ClassifyPresentedToken(ClassifyInput{
		Row:            row,
		PresentedHash:  "other",
		Now:            classifyNow,
		GraceWindow:    classifyGrace,
		Family:         revoked,
		HeadGeneration: 9,
		FamilyMaxAge:   familyMaxAge,
		AbuseThreshold: abuseThreshold,
		PolicyFamily:   true,
		ClaimRole:      user.RoleAdmin,
		ClaimSessionID: otherSess,
		SessionBinding: SessionBindingEnforce,
	})
	if !errors.Is(got.Err, ErrRefreshTokenInvalid) {
		t.Fatal(got.Err)
	}
	if got.RevokeFamily || got.SessionMismatch || got.BumpAbuse {
		t.Fatalf("%+v", got)
	}
}

func TestClassify_RoleMismatchRevokesOnlyWithFamilyPolicy(t *testing.T) {
	withFamily := liveRow()
	familyID := testFamily
	withFamily.FamilyID = &familyID
	without := liveRow()

	cases := []struct {
		name   string
		row    *RefreshToken
		policy bool
		revoke bool
	}{
		{name: "no family id", row: without, policy: true, revoke: false},
		{name: "policy off", row: withFamily, policy: false, revoke: false},
		{name: "policy on and family id", row: withFamily, policy: true, revoke: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyPresentedToken(ClassifyInput{
				Row:           tc.row,
				PresentedHash: "hash",
				Now:           classifyNow,
				GraceWindow:   classifyGrace,
				PolicyFamily:  tc.policy,
				ClaimRole:     user.RoleSuperadmin,
			})
			if !errors.Is(got.Err, ErrRefreshTokenClientMismatch) {
				t.Fatal(got.Err)
			}
			if got.RevokeFamily != tc.revoke {
				t.Fatalf("revoke = %v", got.RevokeFamily)
			}
			if tc.revoke && got.RevokeReason != RevokeReasonRoleMismatch {
				t.Fatalf("reason = %s", got.RevokeReason)
			}
			if !tc.revoke && got.RevokeReason != "" {
				t.Fatalf("reason = %s", got.RevokeReason)
			}
		})
	}
}

func TestClassify_EmptyRoleDoesNotMismatch(t *testing.T) {
	got := classify(liveRow(), "hash", nil, 0, false)
	if got.Err != nil || got.Outcome != OutcomeRotated {
		t.Fatalf("%+v", got)
	}
}

func TestClassify_SessionBinding(t *testing.T) {
	familyID := testFamily
	row := liveRow()
	row.FamilyID = &familyID

	t.Run("empty row session is legacy", func(t *testing.T) {
		legacy := liveRow()
		legacy.SessionID = uuid.Nil
		got := ClassifyPresentedToken(ClassifyInput{
			Row: legacy, PresentedHash: "hash", Now: classifyNow, GraceWindow: classifyGrace,
			ClaimSessionID: otherSess, SessionBinding: SessionBindingEnforce,
		})
		if got.Err != nil || got.Outcome != OutcomeRotated || got.SessionMismatch {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("empty claim is legacy", func(t *testing.T) {
		got := ClassifyPresentedToken(ClassifyInput{
			Row: row, PresentedHash: "hash", Now: classifyNow, GraceWindow: classifyGrace,
			ClaimSessionID: uuid.Nil, SessionBinding: SessionBindingEnforce,
		})
		if got.Err != nil || got.Outcome != OutcomeRotated || got.SessionMismatch {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("off continues", func(t *testing.T) {
		got := ClassifyPresentedToken(ClassifyInput{
			Row: row, PresentedHash: "hash", Now: classifyNow, GraceWindow: classifyGrace,
			ClaimSessionID: otherSess, SessionBinding: SessionBindingOff,
		})
		if got.Err != nil || got.Outcome != OutcomeRotated || got.SessionMismatch || got.RevokeFamily {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("log only flags", func(t *testing.T) {
		got := ClassifyPresentedToken(ClassifyInput{
			Row: row, PresentedHash: "hash", Now: classifyNow, GraceWindow: classifyGrace,
			ClaimSessionID: otherSess, SessionBinding: SessionBindingLog, PolicyFamily: true,
		})
		if got.Err != nil || got.Outcome != OutcomeRotated || !got.SessionMismatch || got.RevokeFamily {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("enforce without family policy", func(t *testing.T) {
		got := ClassifyPresentedToken(ClassifyInput{
			Row: row, PresentedHash: "hash", Now: classifyNow, GraceWindow: classifyGrace,
			ClaimSessionID: otherSess, SessionBinding: SessionBindingEnforce,
		})
		if !errors.Is(got.Err, ErrRefreshTokenClientMismatch) || !got.SessionMismatch || got.RevokeFamily {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("enforce with family policy revokes", func(t *testing.T) {
		got := ClassifyPresentedToken(ClassifyInput{
			Row: row, PresentedHash: "hash", Now: classifyNow, GraceWindow: classifyGrace,
			ClaimSessionID: otherSess, SessionBinding: SessionBindingEnforce, PolicyFamily: true,
		})
		if !errors.Is(got.Err, ErrRefreshTokenClientMismatch) || !got.SessionMismatch || !got.RevokeFamily {
			t.Fatalf("%+v", got)
		}
		if got.RevokeReason != RevokeReasonSessionMismatch {
			t.Fatalf("reason = %s", got.RevokeReason)
		}
	})
}

func TestClassify_ExpiryBeforeFamily(t *testing.T) {
	row := liveRow()
	row.ExpiresAt = classifyNow
	familyID := testFamily
	row.FamilyID = &familyID
	revoked := liveFamily()
	at := classifyNow.Add(-time.Minute)
	revoked.RevokedAt = &at

	got := classify(row, "hash", revoked, 9, true)
	if !errors.Is(got.Err, ErrRefreshTokenExpired) {
		t.Fatal(got.Err)
	}
	if got.RevokeFamily {
		t.Fatal("expiry must not revoke")
	}
}

func TestClassify_RevokedFamilyDeniesLiveRow(t *testing.T) {
	row := liveRow()
	familyID := testFamily
	row.FamilyID = &familyID
	revoked := liveFamily()
	at := classifyNow.Add(-time.Minute)
	revoked.RevokedAt = &at

	got := classify(row, "hash", revoked, 0, true)
	if !errors.Is(got.Err, ErrRefreshTokenFamilyRevoked) {
		t.Fatal(got.Err)
	}
}

func TestClassify_FamilyMaxAgeIsExpiry(t *testing.T) {
	row := liveRow()
	familyID := testFamily
	row.FamilyID = &familyID
	family := liveFamily()
	family.CreatedAt = classifyNow.Add(-familyMaxAge - time.Second)

	got := classify(row, "hash", family, 0, true)
	if !errors.Is(got.Err, ErrRefreshTokenExpired) {
		t.Fatal(got.Err)
	}

	family.CreatedAt = classifyNow.Add(-familyMaxAge)
	got = classify(row, "hash", family, 0, true)
	if got.Err != nil || got.Outcome != OutcomeRotated {
		t.Fatalf("exact cap should still rotate: %+v", got)
	}
}

func TestClassify_LiveRotates(t *testing.T) {
	got := classify(liveRow(), "hash", liveFamily(), 0, true)
	if got.Err != nil || got.Outcome != OutcomeRotated || got.BumpAbuse || got.RevokeFamily {
		t.Fatalf("%+v", got)
	}
}

func TestClassify_LegacyGraceHasNoErrorOrWrite(t *testing.T) {
	row := liveRow()
	row.IsActive = false
	at := classifyNow.Add(-time.Hour)
	row.RevokedAt = &at
	got := classify(row, "hash", liveFamily(), 9, true)
	if got.Err != nil || got.Outcome != OutcomeLegacyGrace || got.BumpAbuse || got.RevokeFamily {
		t.Fatalf("%+v", got)
	}
}

func TestClassify_GraceEdge(t *testing.T) {
	edge := classifyNow.Add(-classifyGrace)
	row := liveRow()
	row.IsActive = false
	row.RevokedAt = &edge
	row.SupersededAt = &edge

	got := classify(row, "hash", nil, 0, true)
	if got.Err != nil || got.Outcome != OutcomeGrace {
		t.Fatalf("on the edge: %+v", got)
	}

	past := edge.Add(-time.Nanosecond)
	row.RevokedAt = &past
	row.SupersededAt = &past
	got = classify(row, "hash", nil, 9, true)
	if got.Err != nil || got.Outcome != OutcomeStale || got.BumpAbuse || got.RevokeFamily {
		t.Fatalf("one nanosecond past grace: %+v", got)
	}
}

func TestClassify_StaleWithoutFamilyDoesNotJudge(t *testing.T) {
	row := staleRow(0)
	row.FamilyID = nil
	got := classify(row, "hash", nil, 9, true)
	if got.Err != nil || got.Outcome != OutcomeStale || got.BumpAbuse || got.RevokeFamily {
		t.Fatalf("%+v", got)
	}
}

func TestClassify_PolicyOffIgnoresRevokedFamilyAndHeadGap(t *testing.T) {
	revoked := liveFamily()
	at := classifyNow.Add(-time.Minute)
	revoked.RevokedAt = &at
	revoked.AbuseCount = abuseThreshold + 5

	got := classify(staleRow(0), "hash", revoked, 9, false)
	if got.Err != nil || got.Outcome != OutcomeStale || got.BumpAbuse || got.RevokeFamily {
		t.Fatalf("%+v", got)
	}
	if errors.Is(got.Err, ErrRefreshTokenFamilyRevoked) || errors.Is(got.Err, ErrRefreshTokenReuseDetected) {
		t.Fatal(got.Err)
	}
}

func TestClassify_HeadGapOfTwoRevokes(t *testing.T) {
	got := classify(staleRow(3), "hash", liveFamily(), 5, true)
	if got.Outcome != OutcomeStale || !errors.Is(got.Err, ErrRefreshTokenReuseDetected) {
		t.Fatalf("%+v", got)
	}
	if !got.RevokeFamily || got.RevokeReason != RevokeReasonHeadGap || got.BumpAbuse {
		t.Fatalf("%+v", got)
	}
}

func TestClassify_HeadGapOfOneBumpsUntilThreshold(t *testing.T) {
	under := liveFamily()
	got := classify(staleRow(4), "hash", under, 5, true)
	if got.Err != nil || got.Outcome != OutcomeStale || !got.BumpAbuse || got.RevokeFamily {
		t.Fatalf("under: %+v", got)
	}

	atThreshold := liveFamily()
	atThreshold.AbuseCount = abuseThreshold - 1
	got = classify(staleRow(4), "hash", atThreshold, 5, true)
	if got.Outcome != OutcomeStale || !errors.Is(got.Err, ErrRefreshTokenReuseDetected) {
		t.Fatalf("threshold: %+v", got)
	}
	if !got.BumpAbuse || !got.RevokeFamily || got.RevokeReason != RevokeReasonAbuseThreshold {
		t.Fatalf("threshold decision: %+v", got)
	}
}

func TestClassify_GraceOutranksHeadGap(t *testing.T) {
	row := staleRow(1)
	at := classifyNow.Add(-time.Second)
	row.RevokedAt = &at
	row.SupersededAt = &at
	got := classify(row, "hash", liveFamily(), 6, true)
	if got.Err != nil || got.Outcome != OutcomeGrace || got.RevokeFamily || got.BumpAbuse {
		t.Fatalf("%+v", got)
	}
}

func TestClassify_NilRow(t *testing.T) {
	got := classify(nil, "hash", liveFamily(), 0, true)
	if !errors.Is(got.Err, ErrRefreshTokenNotFound) {
		t.Fatal(got.Err)
	}
}

func TestTokenFamily_IsRevoked(t *testing.T) {
	at := classifyNow
	if (*TokenFamily)(nil).IsRevoked() {
		t.Fatal("nil family")
	}
	if liveFamily().IsRevoked() {
		t.Fatal("live family")
	}
	if !(&TokenFamily{RevokedAt: &at}).IsRevoked() {
		t.Fatal("revoked family")
	}
}
