package run

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/run/stream"
)

func (r *Run) Stream(
	x context.Context,
	s ...string,
) *stream.Stream {
	c := r.build(x, s...)
	reader, e := c.StdoutPipe()
	errors.Panic(e)
	errors.Panic(c.Start())

	return stream.New(reader, c)
}
