package apply_runner

import "github.com/funtimecoding/soil/pkg/provision/model/pause"

func (r *Runner) Paused() *pause.Pause {
	return r.provision.Paused()
}
