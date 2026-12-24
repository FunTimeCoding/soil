package runner

import "context"

func (r *Runner) loadPause(x context.Context) {
	if r.pauses == nil {
		return
	}

	p, e := r.pauses.Current(x)

	if e != nil {
		r.capture(e)

		return
	}

	r.pauseMutex.Lock()
	r.paused = p
	r.pauseMutex.Unlock()
}
