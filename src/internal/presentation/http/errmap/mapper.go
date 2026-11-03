package errmap

import (
	"errors"
	"net/http"

	appauth "mavlink-device-management-service/internal/application/auth"
	appchangepassword "mavlink-device-management-service/internal/application/changepassword"
	appcreateuser "mavlink-device-management-service/internal/application/createuser"
	applogout "mavlink-device-management-service/internal/application/logout"
	appsetpassword "mavlink-device-management-service/internal/application/setpassword"
	appuserstatus "mavlink-device-management-service/internal/application/userstatus"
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
		errors.Is(err, middleware.ErrAccessRequired),
		errors.Is(err, appchangepassword.ErrCurrentPasswordInvalid):
		return http.StatusUnauthorized
	case errors.Is(err, middleware.ErrForbidden),
		errors.Is(err, appchangepassword.ErrAccountNotActive),
		errors.Is(err, appsetpassword.ErrCannotSetOwnPassword),
		errors.Is(err, appsetpassword.ErrCannotSetSuperadminPassword),
		errors.Is(err, appuserstatus.ErrCannotChangeOwnStatus),
		errors.Is(err, appuserstatus.ErrCannotChangeSuperadminStatus),
		errors.Is(err, appcreateuser.ErrCannotCreateSuperadmin):
		return http.StatusForbidden
	case errors.Is(err, middleware.ErrPrincipalMissing):
		return http.StatusInternalServerError
	case errors.Is(err, applogout.ErrSessionNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrIdentityNotFound),
		errors.Is(err, domain.ErrGrantNotFound),
		errors.Is(err, domain.ErrPublicationNotFound),
		errors.Is(err, domain.ErrUserNotFound),
		errors.Is(err, domain.ErrSoftwarePackageNotFound),
		errors.Is(err, domain.ErrSystemSettingsNotFound),
		errors.Is(err, domain.ErrDroneNotFound),
		errors.Is(err, domain.ErrDMLinkNotFound),
		errors.Is(err, domain.ErrGCSControllerNotFound),
		errors.Is(err, domain.ErrConnectionNotFound),
		errors.Is(err, domain.ErrConnectionPackageNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrSystemSettingsUnavailable):
		return http.StatusServiceUnavailable
	case errors.Is(err, domain.ErrFingerprintConflict),
		errors.Is(err, domain.ErrIdentityHasGrants),
		errors.Is(err, domain.ErrGrantConflict),
		errors.Is(err, domain.ErrAlreadyInactive),
		errors.Is(err, domain.ErrAlreadyActive),
		errors.Is(err, domain.ErrUserAlreadyInactive),
		errors.Is(err, domain.ErrUserAlreadyActive),
		errors.Is(err, domain.ErrUsernameConflict),
		errors.Is(err, domain.ErrSoftwarePackageConflict),
		errors.Is(err, domain.ErrSoftwarePackageInactive),
		errors.Is(err, domain.ErrDroneAlreadyInactive),
		errors.Is(err, domain.ErrDroneAlreadyActive),
		errors.Is(err, domain.ErrDMLinkConflict),
		errors.Is(err, domain.ErrDMLinkAlreadyInactive),
		errors.Is(err, domain.ErrDMLinkAlreadyActive),
		errors.Is(err, domain.ErrGCSControllerConflict),
		errors.Is(err, domain.ErrGCSControllerAlreadyInactive),
		errors.Is(err, domain.ErrGCSControllerAlreadyActive),
		errors.Is(err, domain.ErrConnectionAlreadyInactive),
		errors.Is(err, domain.ErrConnectionAlreadyActive):
		return http.StatusConflict
	case errors.Is(err, domain.ErrConnectionConflict),
		errors.Is(err, binding.ErrInvalidJSON),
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
