package policy

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"mavlink-device-management-service/internal/domain"
)

// maxDescription matches the identity description ceiling.
const maxDescription = 512

// ParseDescription trims and requires 1–512 runes with no control characters.
func ParseDescription(s string) (string, error) {
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	if n < 1 || n > maxDescription || strings.ContainsFunc(s, unicode.IsControl) {
		return "", domain.ErrInvalidDescription
	}
	return s, nil
}
