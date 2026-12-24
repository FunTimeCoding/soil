package apply_runner

import "context"

func (r *Runner) cleanup(x context.Context) error {
	if e := r.store.Cleanup(x); e != nil {
		return e
	}

	return r.events.Cleanup(x)
}
