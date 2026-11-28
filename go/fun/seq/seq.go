package seq

import "iter"

// First returns the first element in the sequence along with a boolean set to false if there was
// nothing left in the sequence.
func First[T any](seq iter.Seq[T]) (T, bool) {
	for ela := range seq {
		return ela, true
	}
	var ela T
	return ela, false
}

func Fold[T any](fun func(T, T) T, acc T, rest iter.Seq[T]) T {
	for el := range rest {
		acc = fun(acc, el)
	}
	return acc
}
