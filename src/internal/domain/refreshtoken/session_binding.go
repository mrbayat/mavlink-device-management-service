package refreshtoken

import "github.com/google/uuid"

// SessionBindingMode is how a refresh token's session claim is compared with
// the stored row.
type SessionBindingMode string

const (
	SessionBindingOff     SessionBindingMode = "off"
	SessionBindingLog     SessionBindingMode = "log"
	SessionBindingEnforce SessionBindingMode = "enforce"
)

func sessionMismatch(in ClassifyInput) bool {
	if in.SessionBinding == SessionBindingOff || in.SessionBinding == "" {
		return false
	}
	if in.Row == nil {
		return false
	}
	// Hash mismatch is a different token, not a session-binding question.
	if in.Row.TokenHash != in.PresentedHash {
		return false
	}
	// Either side empty is a token from before this check. It must not burn
	// the request.
	if in.Row.SessionID == uuid.Nil || in.ClaimSessionID == uuid.Nil {
		return false
	}
	return in.Row.SessionID != in.ClaimSessionID
}
