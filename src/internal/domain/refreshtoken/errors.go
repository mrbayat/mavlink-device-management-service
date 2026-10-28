package refreshtoken

import "errors"

// Refresh-token flow. Error() text is for server logs and is never sent to the
// client. Theft is only ReuseDetected and FamilyRevoked. Stale is almost always
// a late network retry, not theft, so it is not terminal.
var (
	// ErrFamilyNotFound is a persistence miss for a family row. It is not a
	// client refresh code; ErrorCode does not classify it.
	ErrFamilyNotFound = errors.New("refresh token family not found")

	ErrRefreshTokenMissing        = newRefreshError("refresh token missing", CodeRefreshTokenMissing, true)
	ErrRefreshTokenInvalid        = newRefreshError("refresh token invalid", CodeRefreshTokenInvalid, true)
	ErrRefreshTokenClientMismatch = newRefreshError("refresh token client type mismatch", CodeRefreshTokenClientMismatch, true)
	ErrRefreshTokenNotFound       = newRefreshError("refresh token not found", CodeRefreshTokenNotFound, true)
	ErrRefreshTokenExpired        = newRefreshError("refresh token expired", CodeRefreshTokenExpired, true)

	ErrRefreshTokenStale = newRefreshError("refresh token stale", CodeRefreshTokenStale, false)

	ErrRefreshTokenFamilyRevoked = newRefreshError("refresh token family revoked", CodeRefreshTokenFamilyRevoked, true)

	ErrRefreshTokenReuseDetected = newRefreshError("refresh token reuse detected", CodeRefreshTokenReuseDetected, true)

	ErrRefreshTemporarilyUnavailable = newRefreshError("refresh temporarily unavailable", CodeRefreshTemporarilyUnavailable, false)
)
