package system

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func Pipe(
	x context.Context,
	input string,
	s ...string,
) (string, string) {
	return run.New().Pipe(x, input, s...)
}
