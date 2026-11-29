package ostr

import "strings"

// Str is an object string providing access to functions from the Go standard library in a way that
// is convenient to use with functional programming.
type Str string

// IsPrefix reports whether s is a prefix of other.
func (s Str) IsPrefix(other string) bool { return strings.HasPrefix(other, string(s)) }

// CutLeft removes the s prefix from other, reporting whether it was present.
func (s Str) CutLeft(other string) (string, bool) { return strings.CutPrefix(other, string(s)) }

////////////////////
// Free functions //

// Empty returns true when s is empty.
func Empty[S ~string](s S) bool { return len(s) == 0 }
