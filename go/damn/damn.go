package damn

import (
	"fmt"
	"os"
)

func Fatal(args ...any) {
	fmt.Fprintln(os.Stderr, append([]any{"Fatal:"}, args...)...)
	os.Exit(1)
}

func Must[T any](res T, err error) T {
	if err != nil {
		Fatal(err)
	}
	return res
}

func Must0(err error) {
	if err != nil {
		Fatal(err)
	}
}

// Qualify adds a `prefix: ` prefix to an existing error (does nothing if err is nil).
func Qualify(err error, prefix string) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s: %w", prefix, err)
}
