package agent_runner

import "context"

func (r *Runner) Start(x context.Context) {
	r.scope.Open(x)
}
