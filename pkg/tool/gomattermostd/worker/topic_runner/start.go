package topic_runner

import "context"

func (r *Runner) Start(x context.Context) {
	r.clock.Start(x)
}
