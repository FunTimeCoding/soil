package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) lift(x context.Context) error {
	if r.pauses == nil {
		return unavailable.Format(constant.RunnerPauseUnsupported)
	}

	if e := r.pauses.Clear(x); e != nil {
		return e
	}

	r.pauseMutex.Lock()
	r.paused = nil
	r.pauseMutex.Unlock()

	return nil
}
