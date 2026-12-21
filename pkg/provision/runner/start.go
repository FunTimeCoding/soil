package runner

import "context"

func (r *Runner) Start(x context.Context) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.closed {
		return
	}

	r.started = true
	go r.run(r.scope.Open(x))
}
