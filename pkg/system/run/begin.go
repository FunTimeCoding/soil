package run

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/system/run/process"
)

func (r *Run) Begin(
	x context.Context,
	s ...string,
) face.Process {
	c := r.build(x, s...)
	p := process.NewPiped(c)
	errors.PanicOnError(c.Start())

	return p
}
