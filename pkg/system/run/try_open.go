package run

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run/process"
	"os"
)

func (r *Run) TryOpen(
	x context.Context,
	s ...string,
) (*process.Process, error) {
	c := r.build(x, s...)

	if r.stdio {
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
	}

	if e := c.Start(); e != nil {
		return nil, e
	}

	return process.New(c), nil
}
