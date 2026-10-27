package domain

import "errors"

var (
	ErrInvalidRole        = errors.New("identity role is invalid")
	ErrInvalidFingerprint = errors.New("identity fingerprint is invalid")
	ErrInvalidDisplayName = errors.New("identity display name is invalid")
	ErrInvalidDescription = errors.New("identity description is invalid")

	ErrAlreadyInactive      = errors.New("identity is already inactive")
	ErrIdentityNotFound     = errors.New("identity not found")
	ErrFingerprintConflict  = errors.New("identity fingerprint already exists")
)

// IsValidation reports input errors, not not-found or already-inactive.
func IsValidation(err error) bool {
	switch {
	case errors.Is(err, ErrInvalidRole),
		errors.Is(err, ErrInvalidFingerprint),
		errors.Is(err, ErrInvalidDisplayName),
		errors.Is(err, ErrInvalidDescription):
		return true
	}
	return false
}
