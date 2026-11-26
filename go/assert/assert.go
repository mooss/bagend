package assert

import (
	"fmt"
	"reflect"
	"testing"
)

// Case is a test table entry with expected value and error flag.
type Case[I any, W any] struct {
	// Name is the name of the test.
	Name string
	// Input is the input data.
	Input I
	// Want is the desired result.
	Want W
	// WantErr is true when the input data is supposed to trigger an error.
	WantErr bool
}

// A holds a *testing.A and provides methods wrapping assert functions.
// Every function in this package whose first argument is a *testing.A is registered as a A
// method, forwarding A and its arguments to the function.
//
// For instance, the function:
//
//	func Must[A any](t *testing.A, v A, err error) A
//
// Is registered as:
//
//	func (w A) Must[A any](v A, err error) A { return Must(w.A, v, err) }
type A struct {
	T *testing.T
}

// New creates a new wrapper holding t.
func New(t *testing.T) A { return A{t} }

func (a A) RunCases[Case any](
	groupname string, fun func(A, Case), cases ...Case,
) {
	if len(cases) == 0 {
		a.T.Fatalf("%s was given no test cases", groupname)
	}

	a.T.Run(groupname, func(t *testing.T) {
		t.Helper()
		for num, c := range cases {
			name := fmt.Sprintf("n°%d", num)
			if pname := getStringField("Name", c); pname != nil && *pname != "" {
				name = *pname
			}

			t.Run(name, func(t *testing.T) {
				t.Helper()
				fun(New(t), c)
			})
		}
	})
}

//////////////////////////
// testing.T forwarding //

func (a A) Fatal(args ...any)                 { a.T.Fatal(args...) }
func (a A) Fatalf(format string, args ...any) { a.T.Fatalf(format, args...) }
func (a A) Helper()                           { a.T.Helper() }

func (a A) Run(name string, fun func(A)) {
	a.T.Run(name, func(t *testing.T) {
		t.Helper()
		fun(New(t))
	})
}

func (a A) TempDir() string { return a.T.TempDir() }

/////////////////
// Local utils //

func getStringField(field string, data any) *string {
	v := reflect.Indirect(reflect.ValueOf(data))
	if !v.IsValid() || v.Kind() != reflect.Struct {
		return nil
	}

	f := v.FieldByName(field)
	if !f.IsValid() || f.Kind() != reflect.String {
		return nil
	}

	res := f.String()
	return &res
}
