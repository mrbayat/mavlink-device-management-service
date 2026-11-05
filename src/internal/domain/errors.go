package domain

import "errors"

var (
	ErrInvalidDisplayName = errors.New("display name is invalid")
	ErrInvalidDescription = errors.New("description is invalid")
	ErrInvalidStatus      = errors.New("status is invalid")

	ErrAlreadyInactive = errors.New("resource is already inactive")
	ErrAlreadyActive   = errors.New("resource is already active")

	ErrPublicationNotFound   = errors.New("router publication not found")
	ErrInvalidPolicyRevision = errors.New("router policy revision counter is invalid")

	ErrInvalidCertRole     = errors.New("certificate role is invalid")
	ErrInvalidCertID       = errors.New("certificate id is invalid")
	ErrInvalidCertDNS      = errors.New("certificate dns is invalid")
	ErrInvalidCertMaterial = errors.New("certificate material is invalid")

	ErrInvalidSystemSettingsCA            = errors.New("system settings ca is invalid")
	ErrInvalidSystemSettingsServer        = errors.New("system settings server cert is invalid")
	ErrInvalidSystemSettingsRouterAddress = errors.New("system settings router address is invalid")
	ErrInvalidSystemSettingsRouterPort    = errors.New("system settings router port is invalid")
	ErrSystemSettingsNotFound             = errors.New("system settings not found")
	ErrSystemSettingsUnavailable          = errors.New("system settings unavailable")

	ErrInvalidUsername     = errors.New("user username is invalid")
	ErrInvalidFullname     = errors.New("user fullname is invalid")
	ErrInvalidPasswordHash = errors.New("user password hash is invalid")
	ErrInvalidUserRole     = errors.New("user role is invalid")
	ErrInvalidCreatedBy    = errors.New("user created_by is invalid")
	ErrInvalidPassword     = errors.New("user password is invalid")
	ErrInvalidUserID       = errors.New("user id is invalid")
	ErrInvalidSessionID    = errors.New("session id is invalid")
	ErrUserNotFound        = errors.New("user not found")
	ErrUsernameConflict    = errors.New("user username already exists")
	ErrUserAlreadyInactive = errors.New("user is already inactive")
	ErrUserAlreadyActive   = errors.New("user is already active")

	ErrInvalidSoftwarePackageName        = errors.New("software package name is invalid")
	ErrInvalidSoftwarePackageDescription = errors.New("software package description is invalid")
	ErrInvalidSoftwareType               = errors.New("software package type is invalid")
	ErrInvalidOSType                     = errors.New("software package os type is invalid")
	ErrInvalidSoftwarePackageVersion     = errors.New("software package version is invalid")
	ErrInvalidSoftwarePackageChecksum    = errors.New("software package checksum is invalid")
	ErrInvalidSoftwarePackageBinary      = errors.New("software package binary is invalid")
	ErrInvalidSoftwarePackageFormat      = errors.New("software package format must be zip")
	ErrInvalidSoftwarePackageFilename    = errors.New("software package filename is invalid")
	ErrInvalidSoftwarePackageContentType = errors.New("software package content type is invalid")
	ErrInvalidSoftwarePackageIsLatest    = errors.New("software package is_latest is invalid")
	ErrSoftwarePackageTooLarge           = errors.New("software package binary is too large")
	ErrSoftwarePackageConflict           = errors.New("software package version already exists")
	ErrSoftwarePackageNotFound           = errors.New("software package not found")
	ErrSoftwarePackageInactive           = errors.New("software package is inactive")

	ErrInvalidDroneType     = errors.New("drone type is invalid")
	ErrDroneNotFound        = errors.New("drone not found")
	ErrDroneAlreadyInactive = errors.New("drone is already inactive")
	ErrDroneAlreadyActive   = errors.New("drone is already active")

	ErrInvalidDMLink           = errors.New("dm link is invalid")
	ErrInvalidDMLinkIdentifier = errors.New("dm link identifier is invalid")
	ErrInvalidDMLinkClientLink = errors.New("dm link client link is invalid")
	ErrDMLinkNotFound          = errors.New("dm link not found")
	ErrDMLinkConflict          = errors.New("dm link already exists")
	ErrDMLinkAlreadyInactive   = errors.New("dm link is already inactive")
	ErrDMLinkAlreadyActive     = errors.New("dm link is already active")

	ErrInvalidGCSController           = errors.New("gcs controller is invalid")
	ErrInvalidGCSControllerIdentifier = errors.New("gcs controller identifier is invalid")
	ErrInvalidGCSControllerIP         = errors.New("gcs controller ip is invalid")
	ErrInvalidGCSControllerPort       = errors.New("gcs controller port is invalid")
	ErrGCSControllerNotFound          = errors.New("gcs controller not found")
	ErrGCSControllerConflict          = errors.New("gcs controller already exists")
	ErrGCSControllerAlreadyInactive   = errors.New("gcs controller is already inactive")
	ErrGCSControllerAlreadyActive     = errors.New("gcs controller is already active")

	ErrInvalidConnection         = errors.New("connection is invalid")
	ErrConnectionNotFound        = errors.New("connection not found")
	ErrConnectionConflict        = errors.New("connection already exists")
	ErrConnectionAlreadyInactive = errors.New("connection is already inactive")
	ErrConnectionAlreadyActive   = errors.New("connection is already active")

	ErrInvalidConnectionPackage  = errors.New("connection package is invalid")
	ErrConnectionPackageNotFound = errors.New("connection package not found")

	ErrPresenceEventInvalid          = errors.New("presence event is invalid")
	ErrPresenceEventUnknown          = errors.New("presence event type is unknown")
	ErrPresenceConnectionNotFound    = errors.New("presence connection not found")
	ErrInvalidPresenceEndpointStatus = errors.New("presence endpoint status is invalid")
	ErrInvalidPresenceStatus         = errors.New("presence status is invalid")
)

// IsValidation reports input errors, not not-found or already-inactive.
func IsValidation(err error) bool {
	switch {
	case errors.Is(err, ErrInvalidDisplayName),
		errors.Is(err, ErrInvalidDescription),
		errors.Is(err, ErrInvalidStatus),
		errors.Is(err, ErrInvalidCertRole),
		errors.Is(err, ErrInvalidCertID),
		errors.Is(err, ErrInvalidCertDNS),
		errors.Is(err, ErrInvalidCertMaterial),
		errors.Is(err, ErrInvalidSystemSettingsCA),
		errors.Is(err, ErrInvalidSystemSettingsServer),
		errors.Is(err, ErrInvalidSystemSettingsRouterAddress),
		errors.Is(err, ErrInvalidSystemSettingsRouterPort),
		errors.Is(err, ErrInvalidUsername),
		errors.Is(err, ErrInvalidFullname),
		errors.Is(err, ErrInvalidPasswordHash),
		errors.Is(err, ErrInvalidUserRole),
		errors.Is(err, ErrInvalidCreatedBy),
		errors.Is(err, ErrInvalidPassword),
		errors.Is(err, ErrInvalidUserID),
		errors.Is(err, ErrInvalidSessionID),
		errors.Is(err, ErrInvalidSoftwarePackageName),
		errors.Is(err, ErrInvalidSoftwarePackageDescription),
		errors.Is(err, ErrInvalidSoftwareType),
		errors.Is(err, ErrInvalidOSType),
		errors.Is(err, ErrInvalidSoftwarePackageVersion),
		errors.Is(err, ErrInvalidSoftwarePackageChecksum),
		errors.Is(err, ErrInvalidSoftwarePackageBinary),
		errors.Is(err, ErrInvalidSoftwarePackageFormat),
		errors.Is(err, ErrInvalidSoftwarePackageFilename),
		errors.Is(err, ErrInvalidSoftwarePackageContentType),
		errors.Is(err, ErrInvalidSoftwarePackageIsLatest),
		errors.Is(err, ErrSoftwarePackageTooLarge),
		errors.Is(err, ErrInvalidDroneType),
		errors.Is(err, ErrInvalidDMLink),
		errors.Is(err, ErrInvalidDMLinkIdentifier),
		errors.Is(err, ErrInvalidDMLinkClientLink),
		errors.Is(err, ErrInvalidGCSController),
		errors.Is(err, ErrInvalidGCSControllerIdentifier),
		errors.Is(err, ErrInvalidGCSControllerIP),
		errors.Is(err, ErrInvalidGCSControllerPort),
		errors.Is(err, ErrInvalidConnection),
		errors.Is(err, ErrInvalidConnectionPackage),
		errors.Is(err, ErrPresenceEventInvalid),
		errors.Is(err, ErrInvalidPresenceEndpointStatus),
		errors.Is(err, ErrInvalidPresenceStatus):
		return true
	}
	return false
}
