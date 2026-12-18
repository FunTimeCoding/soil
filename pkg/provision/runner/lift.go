package runner

import (
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) lift() error {
	if r.pauses == nil {
		return unavailable.Format(constant.RunnerPauseUnsupported)
	}

	if e := r.pauses.Clear(); e != nil {
		return e
	}

	r.pauseMutex.Lock()
	r.paused = nil
	r.pauseMutex.Unlock()

	return nil
}
