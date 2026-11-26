package assert

import (
	"reflect"
)

// Compare fails when compare(got, want) returns false.
func (a A) Compare[T any](got, want T, name string, compare func(a, b T) bool) {
	a.Helper()
	if !compare(got, want) {
		a.Fatalf("%s(%#v, %#v) failed", name, got, want)
	}
}

// Equal fails if got != want according to reflect.DeepEqual.
func (a A) Equal[T any](got, want T) {
	a.Helper()
	if !reflect.DeepEqual(got, want) {
		a.Fatalf("Equal failed:\ngot  %#v\nwant %#v", got, want)
	}
}
