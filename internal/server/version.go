package server

import (
	"strconv"
	"strings"
)

// IsNewerVersion compares two version strings (e.g. "15.35.0" vs "15.30.0").
// Numeric segments are compared in order; if parsing fails, non-equal trimmed strings are treated as newer.
func IsNewerVersion(latest, current string) bool {
	lParts, lOk := parseVersionParts(latest)
	cParts, cOk := parseVersionParts(current)
	if !lOk || !cOk {
		return strings.TrimSpace(latest) != strings.TrimSpace(current)
	}

	maxLen := len(lParts)
	if len(cParts) > maxLen {
		maxLen = len(cParts)
	}

	for i := 0; i < maxLen; i++ {
		var lv, cv int
		if i < len(lParts) {
			lv = lParts[i]
		}
		if i < len(cParts) {
			cv = cParts[i]
		}
		if lv > cv {
			return true
		}
		if lv < cv {
			return false
		}
	}
	return false
}

func parseVersionParts(v string) ([]int, bool) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if v == "" {
		return nil, false
	}

	// Strip optional suffix like "_beta" or "-rc1" for numeric comparison.
	if idx := strings.IndexAny(v, "_-"); idx >= 0 {
		v = v[:idx]
	}

	rawParts := strings.Split(v, ".")
	parts := make([]int, 0, len(rawParts))
	for _, p := range rawParts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, false
		}
		parts = append(parts, n)
	}
	return parts, len(parts) > 0
}
