package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) timed(x context.Context) {
	if r.holding(x, constant.RunnerTriggerTimer) {
		return
	}

	r.apply(x, nil, constant.RunnerTriggerTimer)
}
