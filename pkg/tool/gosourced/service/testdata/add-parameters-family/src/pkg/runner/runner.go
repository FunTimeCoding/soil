package runner

import "example/pkg/clock"

type Runner struct {
	clock *clock.Clock
}

func (r *Runner) Start() {
	r.clock.Start()
}

func (r *Runner) Close() {
	r.clock.Close()
}
