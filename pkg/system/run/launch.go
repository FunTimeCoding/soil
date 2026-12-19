package run

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (r *Run) Launch(
	x context.Context,
	s ...string,
) {
	c := r.build(x, s...)
	e := c.Start()

	if r.Panic {
		errors.PanicOnError(e)
	}
}
