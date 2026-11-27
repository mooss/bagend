package assert

import (
	"strings"
)

// StringContains fails if got does not contain the given substring.
func (a A) StringContains(got, substring string) {
	a.T.Helper()
	if !strings.Contains(got, substring) {
		a.Fatalf("%q does not contain %q", got, substring)
	}
}

// StringEndsWith fails unless got ends with suffix.
func (a A) StringEndsWith(got, suffix string) {
	a.T.Helper()
	if !strings.HasSuffix(got, suffix) {
		a.Fatalf("%q does not end with %q", got, suffix)
	}
}

// StringStartsWith fails if got does not start with prefix.
func (a A) StringStartsWith(got, prefix string) {
	a.T.Helper()
	if !strings.HasPrefix(got, prefix) {
		a.Fatalf("%q does not start with %q", got, prefix)
	}
}
