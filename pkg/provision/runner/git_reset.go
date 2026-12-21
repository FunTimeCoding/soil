package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) gitReset(x context.Context) {
	c := r.newRun()
	c.Directory = r.cloneDirectory
	c.Start(
		context.WithoutCancel(x),
		"git",
		"reset",
		"--hard",
		constant.RunnerRemoteBranch,
	)
}
