package domain

import "errors"

var (
	ErrInvalidRole        = errors.New("identity role is invalid")
	ErrInvalidFingerprint = errors.New("identity fingerprint is invalid")
	ErrInvalidDisplayName = errors.New("identity display name is invalid")
	ErrInvalidDescription = errors.New("identity description is invalid")
	ErrInvalidStatus      = errors.New("identity status is invalid")

	ErrAlreadyInactive     = errors.New("identity is already inactive")
	ErrAlreadyActive       = errors.New("identity is already active")
	ErrIdentityNotFound    = errors.New("identity not found")
	ErrFingerprintConflict = errors.New("identity fingerprint already exists")

	ErrGrantNotFound          = errors.New("grant not found")
	ErrGrantConflict          = errors.New("grant already exists")
	ErrInvalidGrantEndpoints  = errors.New("grant endpoints are invalid")

	ErrPublicationNotFound = errors.New("router publication not found")

	ErrInvalidCertRole     = errors.New("certificate role is invalid")
	ErrInvalidCertID       = errors.New("certificate id is invalid")
	ErrInvalidCertDNS      = errors.New("certificate dns is invalid")
	ErrInvalidCertMaterial = errors.New("certificate material is invalid")
)

// IsValidation reports input errors, not not-found or already-inactive.
func IsValidation(err error) bool {
	switch {
	case errors.Is(err, ErrInvalidRole),
		errors.Is(err, ErrInvalidFingerprint),
		errors.Is(err, ErrInvalidDisplayName),
		errors.Is(err, ErrInvalidDescription),
		errors.Is(err, ErrInvalidStatus),
		errors.Is(err, ErrInvalidGrantEndpoints),
		errors.Is(err, ErrInvalidCertRole),
		errors.Is(err, ErrInvalidCertID),
		errors.Is(err, ErrInvalidCertDNS),
		errors.Is(err, ErrInvalidCertMaterial):
		return true
	}
	return false
}
