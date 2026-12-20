package apply_runner

import "context"

func (r *Runner) Start(x context.Context) {
	r.provision.Start(x)
	r.keyClock.Start(x)
}
