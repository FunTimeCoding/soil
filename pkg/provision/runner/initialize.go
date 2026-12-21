package runner

import "context"

func (r *Runner) initialize(x context.Context) {
	if r.initFunction == nil {
		return
	}

	r.recovery.RunContext(x, func() { r.initFunction(x) })
}
