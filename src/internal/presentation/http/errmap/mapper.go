package errmap

import (
	"errors"
	"net/http"

	appauth "mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/presentation/http/binding"
)

// Status maps a use-case or binding error to an HTTP status. It never exposes SQL.
func Status(err error) int {
	if err == nil {
		return http.StatusOK
	}
	switch {
	case errors.Is(err, appauth.ErrInvalidCredentials):
		return http.StatusUnauthorized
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
