package runner

import "other.test/lib/clock"

type Runner struct {
	clock *clock.Clock
}

func (r *Runner) Start() {
	r.clock.Start()
}

func (r *Runner) Close() {
	r.clock.Close()
}
