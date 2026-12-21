package runner

import "github.com/funtimecoding/soil/pkg/errors"

func (r *Runner) loadPause() {
	if r.pauses == nil {
		return
	}

	p, e := r.pauses.Current()
	errors.Panic(e)
	r.pauseMutex.Lock()
	r.paused = p
	r.pauseMutex.Unlock()
}
