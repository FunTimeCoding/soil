package system

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func Run(x context.Context, s ...string) string {
	result, e := RunError(x, s...)
	errors.PanicOnError(e)

	return result
}
