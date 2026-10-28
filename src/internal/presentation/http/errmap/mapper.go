package errmap

import (
	"errors"
	"net/http"

	appauth "mavlink-device-management-service/internal/application/auth"
	applogout "mavlink-device-management-service/internal/application/logout"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/middleware"
)

// Status maps a use-case or binding error to an HTTP status. It never exposes SQL.
func Status(err error) int {
	if err == nil {
		return http.StatusOK
	}
	if errors.Is(err, refreshtoken.ErrRefreshTemporarilyUnavailable) {
		return http.StatusServiceUnavailable
	}
	if _, _, ok := refreshtoken.ErrorCode(err); ok {
		return http.StatusUnauthorized
	}
	switch {
	case errors.Is(err, appauth.ErrInvalidCredentials),
		errors.Is(err, applogout.ErrAccessTokenInvalid),
		errors.Is(err, middleware.ErrAccessRequired):
		return http.StatusUnauthorized
	case errors.Is(err, middleware.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, middleware.ErrPrincipalMissing):
		return http.StatusInternalServerError
	case errors.Is(err, applogout.ErrSessionNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrIdentityNotFound),
		errors.Is(err, domain.ErrGrantNotFound),
		errors.Is(err, domain.ErrPublicationNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrFingerprintConflict),
		errors.Is(err, domain.ErrGrantConflict),
		errors.Is(err, domain.ErrAlreadyInactive),
		errors.Is(err, domain.ErrAlreadyActive):
		return http.StatusConflict
	case errors.Is(err, binding.ErrInvalidJSON),
		errors.Is(err, binding.ErrUnknownField),
		errors.Is(err, binding.ErrTrailingData),
		errors.Is(err, binding.ErrInvalidFieldType),
		errors.Is(err, binding.ErrBodyTooLarge):
		return http.StatusBadRequest
	case domain.IsValidation(err):
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}
