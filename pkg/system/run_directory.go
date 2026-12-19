package system

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func RunDirectory(
	x context.Context,
	directory string,
	s ...string,
) string {
	r := run.New()
	r.Directory = directory

	return r.Start(x, s...)
}
