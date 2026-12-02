package assert

import (
	"reflect"
)

// Compare fails when compare(got, want) returns false.
func (a A) Compare[G, W any](got G, want W, name string, compare func(G, W) bool) {
	a.T.Helper()
	if !compare(got, want) {
		a.Fatalf("%s(%#v, %#v) failed", name, got, want)
	}
}

// Equal fails if got != want according to reflect.DeepEqual.
func (a A) Equal(got, want any) {
	a.T.Helper()
	if !reflect.DeepEqual(got, want) {
		a.Fatalf("Equal failed:\ngot  %#v\nwant %#v", got, want)
	}
}
