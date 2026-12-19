package apply_runner

import "github.com/funtimecoding/soil/pkg/provision/types/status"

func (r *Runner) Status() (*status.Status, error) {
	return r.provision.Status()
}
