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
