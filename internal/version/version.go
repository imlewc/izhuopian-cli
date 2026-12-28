package version

import (
	"strconv"
	"strings"
)

var (
	// Version is overridden at build time via -ldflags.
	Version = "0.1.0"
	// Commit is overridden at build time via -ldflags.
	Commit = "none"
	// BuildDate is overridden at build time via -ldflags.
	BuildDate = "unknown"
)

// Normalize trims whitespace and a leading "v" prefix.
func Normalize(v string) string {
	return strings.TrimPrefix(strings.TrimSpace(v), "v")
}

// ParseSemver parses "major.minor.patch" with optional leading "v" and optional "-prerelease" / "+build".
func ParseSemver(raw string) (major, minor, patch int, prerelease string, ok bool) {
	s := Normalize(raw)
	if s == "" || s == "dev" {
		return 0, 0, 0, "", false
	}
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		prerelease = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, 0, 0, "", false
	}
	maj, err := strconv.Atoi(parts[0])
	if err != nil || maj < 0 {
		return 0, 0, 0, "", false
	}
	min, err := strconv.Atoi(parts[1])
	if err != nil || min < 0 {
		return 0, 0, 0, "", false
	}
	pat := 0
	if len(parts) == 3 {
		pat, err = strconv.Atoi(parts[2])
		if err != nil || pat < 0 {
			return 0, 0, 0, "", false
		}
	}
	return maj, min, pat, prerelease, true
}

// CompareSemver returns -1 if a < b, 0 if a == b, 1 if a > b.
// If either version is unparseable, falls back to exact string comparison for equality.
func CompareSemver(a, b string) int {
	aMaj, aMin, aPat, aPre, aOK := ParseSemver(a)
	bMaj, bMin, bPat, bPre, bOK := ParseSemver(b)
	if !aOK || !bOK {
		na, nb := Normalize(a), Normalize(b)
		if na == nb {
			return 0
		}
		if na == "dev" && bOK {
			return -1
		}
		if aOK && nb == "dev" {
			return 1
		}
		return 0
	}
	switch {
	case aMaj != bMaj:
		if aMaj < bMaj {
			return -1
		}
		return 1
	case aMin != bMin:
		if aMin < bMin {
			return -1
		}
		return 1
	case aPat != bPat:
		if aPat < bPat {
			return -1
		}
		return 1
	case aPre == bPre:
		return 0
	case aPre == "":
		return 1
	case bPre == "":
		return -1
	default:
		if aPre < bPre {
			return -1
		}
		return 1
	}
}
