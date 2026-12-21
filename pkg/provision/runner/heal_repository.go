package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) healRepository(x context.Context) {
	if r.syncFailures >= constant.RunnerHealThreshold {
		r.forceClone(x)

		return
	}

	if r.validRepository(x) {
		return
	}

	r.gitClone(x)
}
