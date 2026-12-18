package runner

import "github.com/funtimecoding/soil/pkg/provision/model/pause"

func (r *Runner) Paused() *pause.Pause {
	r.pauseMutex.Lock()
	defer r.pauseMutex.Unlock()

	if r.paused == nil {
		return nil
	}

	copied := *r.paused

	return &copied
}
