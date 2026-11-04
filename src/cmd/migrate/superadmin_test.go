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
		{"up", "", 7, true},
		{"up", "", 8, false},
		{"goto", "8", 0, true},
		{"goto", "7", 0, false},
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

func TestShouldSeedSystemSettings(t *testing.T) {
	t.Parallel()
	cases := []struct {
		cmd     string
		arg     string
		version uint
		want    bool
	}{
		{"up", "", 0, true},
		{"up", "", 9, true},
		{"up", "", 10, false},
		{"goto", "10", 0, true},
		{"goto", "9", 0, false},
		{"down", "", 0, false},
		{"version", "", 0, false},
	}
	for _, tc := range cases {
		got := shouldSeedSystemSettings(tc.cmd, tc.arg, tc.version)
		if got != tc.want {
			t.Fatalf("%s arg=%q v=%d: got %v want %v", tc.cmd, tc.arg, tc.version, got, tc.want)
		}
	}
}

func TestSQLStringLiteral(t *testing.T) {
	t.Parallel()
	if got := sqlStringLiteral(`a'b`); got != `a''b` {
		t.Fatalf("got %q", got)
	}
}
