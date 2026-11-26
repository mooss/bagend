package damn

import (
	"fmt"
	"os"
)

func Fatal(err error) {
	fmt.Fprintln(os.Stderr, "Fatal:", err)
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
