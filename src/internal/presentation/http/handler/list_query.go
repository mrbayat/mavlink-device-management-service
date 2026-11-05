package handler

import "strings"

// parseOptionalOnline parses query "online": empty → nil; true/1 or false/0; else invalid.
func parseOptionalOnline(raw string) (*bool, bool) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return nil, true
	}
	switch raw {
	case "true", "1":
		v := true
		return &v, true
	case "false", "0":
		v := false
		return &v, true
	default:
		return nil, false
	}
}
