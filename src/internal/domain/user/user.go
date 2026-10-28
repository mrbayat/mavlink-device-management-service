package user

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

const (
	maxUsername = 64
	maxFullname = 128
)

// Role is SUPERADMIN or ADMIN. It is not an identity DEVICE/GCS role.
type Role string

const (
	RoleSuperadmin Role = "SUPERADMIN"
	RoleAdmin      Role = "ADMIN"
)

// Status is ACTIVE or INACTIVE. INACTIVE does not free the username.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// User is a management operator. PasswordHash is a stored hash, not a password.
type User struct {
	ID           uuid.UUID
	Username     string
	PasswordHash string
	Fullname     string
	Role         Role
	Status       Status
	CreatedAt    time.Time
	UpdatedAt    time.Time
	CreatedBy    uuid.UUID
	UpdatedBy    uuid.UUID
}

// New builds an active user with a UUIDv7 id.
// Bootstrap actor UUID, if a later seed needs it, is
// 01900000-0000-7000-8000-000000000001; New requires a real createdBy.
func New(username, passwordHash, fullname string, role Role, createdBy uuid.UUID) (User, error) {
	name, err := NormalizeUsername(username)
	if err != nil {
		return User{}, err
	}
	hash, err := parsePasswordHash(passwordHash)
	if err != nil {
		return User{}, err
	}
	full, err := parseFullname(fullname)
	if err != nil {
		return User{}, err
	}
	role, err = parseRole(role)
	if err != nil {
		return User{}, err
	}
	if createdBy == uuid.Nil {
		return User{}, domain.ErrInvalidCreatedBy
	}
	id, err := uuid.NewV7()
	if err != nil {
		return User{}, err
	}
	now := time.Now().UTC()
	return User{
		ID:           id,
		Username:     name,
		PasswordHash: hash,
		Fullname:     full,
		Role:         role,
		Status:       StatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    createdBy,
		UpdatedBy:    createdBy,
	}, nil
}

// NormalizeUsername trims, lowercases, and applies the same username rule as New.
func NormalizeUsername(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	n := utf8.RuneCountInString(s)
	if n < 1 || n > maxUsername || !hasLetterOrDigit(s) {
		return "", domain.ErrInvalidUsername
	}
	return s, nil
}

// Deactivate marks an active user inactive.
func (u *User) Deactivate(actor uuid.UUID, now time.Time) error {
	if u.Status == StatusInactive {
		return domain.ErrUserAlreadyInactive
	}
	u.Status = StatusInactive
	u.UpdatedBy = actor
	u.UpdatedAt = now.UTC()
	return nil
}

// Activate marks an inactive user active.
func (u *User) Activate(actor uuid.UUID, now time.Time) error {
	if u.Status == StatusActive {
		return domain.ErrUserAlreadyActive
	}
	u.Status = StatusActive
	u.UpdatedBy = actor
	u.UpdatedAt = now.UTC()
	return nil
}

func parseRole(role Role) (Role, error) {
	switch role {
	case RoleSuperadmin, RoleAdmin:
		return role, nil
	default:
		return "", domain.ErrInvalidUserRole
	}
}

func parsePasswordHash(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", domain.ErrInvalidPasswordHash
	}
	return s, nil
}

func parseFullname(s string) (string, error) {
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	if n < 1 || n > maxFullname || strings.ContainsFunc(s, unicode.IsControl) {
		return "", domain.ErrInvalidFullname
	}
	return s, nil
}

func hasLetterOrDigit(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}
