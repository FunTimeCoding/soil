package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) gitReset() {
	c := r.newRun()
	c.Directory = r.cloneDirectory
	c.Start(
		context.Background(),
		"git",
		"reset",
		"--hard",
		constant.RunnerRemoteBranch,
	)
}
