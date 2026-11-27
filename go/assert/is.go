package assert

func (a A) Is[T any](v any) T {
	a.T.Helper()
	got, ok := v.(T)
	if !ok {
		var zero T
		a.Fatalf("type = %T, want %T", v, zero)
	}
	return got
}
