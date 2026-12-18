package runner

import "github.com/funtimecoding/soil/pkg/provision/constant"

func (r *Runner) timed() {
	if r.holding(constant.RunnerTriggerTimer) {
		return
	}

	r.apply(nil, constant.RunnerTriggerTimer)
}
