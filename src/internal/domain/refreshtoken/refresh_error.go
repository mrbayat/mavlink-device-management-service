package refreshtoken

import "errors"

// Stable machine-readable codes for refresh failures. Clients branch on them,
// so the values must not change once released.
const (
	CodeRefreshTokenMissing           = "REFRESH_TOKEN_MISSING"
	CodeRefreshTokenInvalid           = "REFRESH_TOKEN_INVALID"
	CodeRefreshTokenClientMismatch    = "REFRESH_TOKEN_CLIENT_MISMATCH"
	CodeRefreshTokenNotFound          = "REFRESH_TOKEN_NOT_FOUND"
	CodeRefreshTokenExpired           = "REFRESH_TOKEN_EXPIRED"
	CodeRefreshTokenStale             = "REFRESH_TOKEN_STALE"
	CodeRefreshTokenFamilyRevoked     = "REFRESH_TOKEN_FAMILY_REVOKED"
	CodeRefreshTokenReuseDetected     = "REFRESH_TOKEN_REUSE_DETECTED"
	CodeRefreshTemporarilyUnavailable = "REFRESH_TEMPORARILY_UNAVAILABLE"
)

// CodedError is an error that knows how it should be presented to a client.
type CodedError interface {
	error
	ErrorCode() string
	IsTerminal() bool
}

// refreshError is the sentinel type behind every refresh-flow error. Sentinels
// are compared by pointer identity, so errors.Is keeps working through wrapping.
type refreshError struct {
	message  string
	code     string
	terminal bool
}

func newRefreshError(message, code string, terminal bool) *refreshError {
	return &refreshError{message: message, code: code, terminal: terminal}
}

func (e *refreshError) Error() string     { return e.message }
func (e *refreshError) ErrorCode() string { return e.code }
func (e *refreshError) IsTerminal() bool  { return e.terminal }

// ErrorCode walks the Unwrap chain with errors.As. ok is false when err carries
// no presentation contract; callers must not invent a code.
func ErrorCode(err error) (code string, terminal bool, ok bool) {
	var coded CodedError
	if !errors.As(err, &coded) {
		return "", false, false
	}
	return coded.ErrorCode(), coded.IsTerminal(), true
}
