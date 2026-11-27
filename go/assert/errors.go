package assert

import (
	"strings"
)

// ErrorContains fails if err is nil or does not contain sub.
// An empty sub only checks for an error.
func (a A) ErrorContains(err error, sub string) {
	a.T.Helper()
	if err == nil {
		a.Fatalf("expected error containing %q, got nil", sub)
	}
	if sub != "" && !strings.Contains(err.Error(), sub) {
		a.Fatalf("%q does not contain %q", err.Error(), sub)
	}
}

// Must returns v when err is nil, otherwise fails.
func (a A) Must[T any](v T, err error) T {
	a.T.Helper()
	if err != nil {
		a.Fatalf("unexpected error: %v", err)
	}
	return v
}

// MustError fails if err == nil.
func (a A) MustError(err error) {
	a.T.Helper()
	if err == nil {
		a.Fatal("expected error, got nil")
	}
}

// NoError fails if err != nil.
func (a A) NoError(err error) {
	a.T.Helper()
	if err != nil {
		a.Fatalf("unexpected error: %v", err)
	}
}
