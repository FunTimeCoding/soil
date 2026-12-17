package system

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	interruptConstant "github.com/funtimecoding/soil/pkg/interrupt/constant"
	"os"
	"slices"
)

func Exitf(
	code int,
	format string,
	a ...any,
) {
	if slices.ContainsFunc(a, errors.Interrupted) {
		os.Exit(interruptConstant.ExitCode)
	}

	_, _ = fmt.Fprintf(os.Stderr, format, a...)
	os.Exit(code)
}
