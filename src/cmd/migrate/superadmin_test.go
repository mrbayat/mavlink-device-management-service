package main

import "testing"

func TestShouldSeedSuperadmin(t *testing.T) {
	t.Parallel()
	cases := []struct {
		cmd     string
		arg     string
		version uint
		want    bool
	}{
		{"up", "", 0, true},
		{"up", "", 8, true},
		{"up", "", 9, false},
		{"goto", "9", 0, true},
		{"goto", "8", 0, false},
		{"down", "", 0, false},
		{"version", "", 0, false},
	}
	for _, tc := range cases {
		got := shouldSeedSuperadmin(tc.cmd, tc.arg, tc.version)
		if got != tc.want {
			t.Fatalf("%s arg=%q v=%d: got %v want %v", tc.cmd, tc.arg, tc.version, got, tc.want)
		}
	}
}
