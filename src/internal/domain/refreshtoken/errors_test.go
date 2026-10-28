package refreshtoken

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestErrorCode_UnwrapsSentinels(t *testing.T) {
	cases := []struct {
		err      error
		code     string
		terminal bool
	}{
		{ErrRefreshTokenMissing, CodeRefreshTokenMissing, true},
		{ErrRefreshTokenInvalid, CodeRefreshTokenInvalid, true},
		{ErrRefreshTokenClientMismatch, CodeRefreshTokenClientMismatch, true},
		{ErrRefreshTokenNotFound, CodeRefreshTokenNotFound, true},
		{ErrRefreshTokenExpired, CodeRefreshTokenExpired, true},
		{ErrRefreshTokenStale, CodeRefreshTokenStale, false},
		{ErrRefreshTokenFamilyRevoked, CodeRefreshTokenFamilyRevoked, true},
		{ErrRefreshTokenReuseDetected, CodeRefreshTokenReuseDetected, true},
		{ErrRefreshTemporarilyUnavailable, CodeRefreshTemporarilyUnavailable, false},
	}
	for _, tc := range cases {
		wrapped := fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", tc.err))
		if !errors.Is(wrapped, tc.err) {
			t.Fatalf("errors.Is failed for %s", tc.code)
		}
		code, terminal, ok := ErrorCode(wrapped)
		if !ok || code != tc.code || terminal != tc.terminal {
			t.Fatalf("ErrorCode(%s) = %s %v %v", tc.code, code, terminal, ok)
		}
		want := MessageNonTerminal
		if tc.terminal {
			want = MessageTerminal
		}
		if ClientMessage(terminal) != want {
			t.Fatalf("message = %s", ClientMessage(terminal))
		}
	}
}

func TestErrorCode_UnrelatedIsNotClassified(t *testing.T) {
	code, terminal, ok := ErrorCode(fmt.Errorf("query: %w", errors.New("timeout")))
	if ok || code != "" || terminal {
		t.Fatalf("%s %v %v", code, terminal, ok)
	}
	code, terminal, ok = ErrorCode(nil)
	if ok || code != "" || terminal {
		t.Fatalf("nil: %s %v %v", code, terminal, ok)
	}
	code, _, ok = ErrorCode(ErrFamilyNotFound)
	if ok || code != "" {
		t.Fatalf("family miss invented a code: %s", code)
	}
}

func TestClientMessage_DoesNotDescribeTokenState(t *testing.T) {
	for _, message := range []string{ClientMessage(true), ClientMessage(false)} {
		lower := strings.ToLower(message)
		for _, word := range []string{"reuse", "revoked", "expired", "stale", "theft"} {
			if strings.Contains(lower, word) {
				t.Fatalf("%q contains %s", message, word)
			}
		}
	}
	if ErrRefreshTokenStale.Error() == ClientMessage(false) {
		t.Fatal("log text must stay distinct from the client message")
	}
}

func TestReplayCacheKey(t *testing.T) {
	jti := uuid.MustParse("0193b000-0000-7000-8000-00000000000a")
	if got := ReplayCacheKey(jti); got != "auth:refresh_token:replay:"+jti.String() {
		t.Fatal(got)
	}
}
