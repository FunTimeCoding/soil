package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) forceClone(x context.Context) {
	r.logger.Structured(
		"force_clone",
		constant.RunnerConsecutive,
		r.syncFailures,
	)
	r.installClone(r.stageClone(x))
	r.gitConfigure(x)
	r.syncFailures = 0
}
