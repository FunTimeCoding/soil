package apply_runner

import "context"

func (r *Runner) Resume(x context.Context) error {
	return r.provision.Resume(x)
}
