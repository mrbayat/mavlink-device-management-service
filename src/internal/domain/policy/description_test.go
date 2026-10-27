package policy_test

import (
	"strings"
	"testing"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/policy"
)

func TestParseDescription(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		{"plain", "Register new drone", "Register new drone", nil},
		{"trim", "  note  ", "note", nil},
		{"one", "x", "x", nil},
		{"max", strings.Repeat("d", 512), strings.Repeat("d", 512), nil},
		{"empty", "", "", domain.ErrInvalidDescription},
		{"spaces", "   ", "", domain.ErrInvalidDescription},
		{"too_long", strings.Repeat("d", 513), "", domain.ErrInvalidDescription},
		{"control", "bad\nline", "", domain.ErrInvalidDescription},
		{"nul", "bad\x00", "", domain.ErrInvalidDescription},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := policy.ParseDescription(tc.in)
			if err != tc.wantErr {
				t.Fatalf("err=%v want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil && !domain.IsValidation(err) {
				t.Fatalf("want validation: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
