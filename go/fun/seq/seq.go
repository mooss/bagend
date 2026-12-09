package seq

import "iter"

// Count counts the number of elements in a sequence fulfilling pred.
func Count[T any](pred func(T) bool, seq iter.Seq[T]) int {
	res := 0
	for el := range seq {
		if pred(el) {
			res++
		}
	}
	return res
}

// Filter yields all the elements of seq fulfilling pred.
func Filter[T any](pred func(T) bool, seq iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for el := range seq {
			if pred(el) && !yield(el) {
				return
			}
		}
	}
}

// First returns the first element in the sequence along with a boolean set to false if there was
// nothing left in the sequence.
func First[T any](seq iter.Seq[T]) (T, bool) {
	for ela := range seq {
		return ela, true
	}
	var ela T
	return ela, false
}

// Fold applies fun cumulatively to the elements of rest, starting from the initial value acc, and
// returns the resulting accumulated value.
func Fold[T any](fun func(T, T) T, acc T, rest iter.Seq[T]) T {
	for el := range rest {
		acc = fun(acc, el)
	}
	return acc
}

// Map applies fun to each element in seq and yields the result.
func Map[From, To any](fun func(From) To, seq iter.Seq[From]) iter.Seq[To] {
	return func(yield func(To) bool) {
		for el := range seq {
			if !yield(fun(el)) {
				return
			}
		}
	}
}

// Map2 applies fun to each element in seq and yields the result.
func Map2[From, To1, To2 any](fun func(From) (To1, To2), seq iter.Seq[From]) iter.Seq2[To1, To2] {
	return func(yield func(To1, To2) bool) {
		for el := range seq {
			if !yield(fun(el)) {
				return
			}
		}
	}
}

// SplitAfter splits seq into consecutive slices, ending each slice with an element for which pred
// returns true.
// Any trailing elements that do not satisfy pred are yielded as a final slice.
func SplitAfter[T any](pred func(T) bool, seq iter.Seq[T]) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		acc := []T{}
		for el := range seq {
			acc = append(acc, el)
			if pred(el) {
				if !yield(acc) {
					return
				}
				acc = []T{}
			}
		}
		if len(acc) != 0 {
			yield(acc)
		}
	}
}

// Var turns variadic arguments into a sequence.
func Var[T any](args ...T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, arg := range args {
			if !yield(arg) {
				return
			}
		}
	}
}

// WithCount returns a sequence identical to seq along with a pointer to a counter that tracks the
// number of elements yielded from the returned sequence.
func WithCount[T any](seq iter.Seq[T]) (iter.Seq[T], *int) {
	count := new(int)
	return func(yield func(T) bool) {
		for el := range seq {
			*count++
			if !yield(el) {
				return
			}
		}
	}, count
}
