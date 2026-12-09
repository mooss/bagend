// Package fun implements functional programming utilities.
package fun

import "reflect"

// Box transforms the result type of a function to any.
func Box[A, R any](fun func(A) R) func(A) any {
	return func(arg A) any { return fun(arg) }
}

// Erase returns its argument as any.
func Erase[A any](arg A) any { return arg }

// Identity returns its only argument as-is.
func Identity[T any](arg T) T { return arg }

// Not negates a predicate.
func Not[T any](pred func(T) bool) func(T) bool {
	return func(el T) bool { return !pred(el) }
}

// Or returns a function that returns true when one of preds.
func Or[T any](preds ...func(T) bool) func(T) bool {
	return func(el T) bool {
		for _, pred := range preds {
			if pred(el) {
				return true
			}
		}
		return false
	}
}

// And returns a function that returns true when both left and right return true.
func And[T any](preds ...func(T) bool) func(T) bool {
	return func(el T) bool {
		for _, pred := range preds {
			if !pred(el) {
				return false
			}
		}
		return true
	}
}

////////////////////
// Zero functions //

// Coalesce returns its first non-zero value.
func Coalesce[T any](first T, rest ...T) T {
	if !IsZero(first) {
		return first
	}

	for _, elt := range rest {
		if !IsZero(elt) {
			return elt
		}
	}

	return first
}

// IsZero returns true when its argument is a zero value.
func IsZero[T any](arg T) bool {
	val := reflect.ValueOf(arg)
	return !val.IsValid() || val.IsZero()
}

// Zero returns the zero value of the given type.
func Zero[T any]() T {
	var res T
	return res
}

// ZeroDeref safely dereferences its argument using the zero value when it is nil.
func ZeroDeref[T any](argp *T) T {
	if argp == nil {
		return Zero[T]()
	}
	return *argp
}
