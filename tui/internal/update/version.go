package update

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
)

// DevVersion is what a build without -ldflags reports. It is never considered outdated.
const DevVersion = "dev"

// Outdated reports whether latest is a newer version than current, by semver precedence. A development build is never
// outdated. A version that doesn't parse is an error.
func Outdated(current, latest string) (bool, error) {
	if current == DevVersion {
		return false, nil
	}
	cur, err := parseVersion(current)
	if err != nil {
		return false, err
	}
	lat, err := parseVersion(latest)
	if err != nil {
		return false, err
	}
	return cur.compare(lat) < 0, nil
}

// version is a parsed semver. Build metadata ("+...") is dropped since it plays no part in precedence.
type version struct {
	nums [3]int   // major, minor, patch
	pre  []string // dot-separated pre-release identifiers, nil for a release
}

func parseVersion(s string) (version, error) {
	var v version
	core, _, _ := strings.Cut(strings.TrimPrefix(s, "v"), "+")
	core, pre, hasPre := strings.Cut(core, "-")

	parts := strings.Split(core, ".")
	if len(parts) != len(v.nums) {
		return version{}, fmt.Errorf("invalid version %q, want MAJOR.MINOR.PATCH", s)
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return version{}, fmt.Errorf("invalid version %q, bad number %q", s, p)
		}
		v.nums[i] = n
	}
	if hasPre {
		v.pre = strings.Split(pre, ".")
	}
	return v, nil
}

func (v version) compare(o version) int {
	for i := range v.nums {
		if c := cmp.Compare(v.nums[i], o.nums[i]); c != 0 {
			return c
		}
	}
	// A pre-release sorts before the release it leads up to.
	switch {
	case v.pre == nil && o.pre == nil:
		return 0
	case v.pre == nil:
		return 1
	case o.pre == nil:
		return -1
	}
	for i := range min(len(v.pre), len(o.pre)) {
		if c := compareIdentifier(v.pre[i], o.pre[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(v.pre), len(o.pre)) // the longer identifier list is the later one
}

// compareIdentifier compares two pre-release identifiers: numbers numerically, anything else as text, and numbers
// before text.
func compareIdentifier(a, b string) int {
	an, aErr := strconv.Atoi(a)
	bn, bErr := strconv.Atoi(b)
	switch {
	case aErr == nil && bErr == nil:
		return cmp.Compare(an, bn)
	case aErr == nil:
		return -1
	case bErr == nil:
		return 1
	}
	return strings.Compare(a, b)
}
