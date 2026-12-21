package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) gitSync(x context.Context) bool {
	r.gitClean()
	r.gitFetch(x)
	local := r.gitRevision(x, "HEAD")
	remote := r.gitRevision(x, constant.RunnerRemoteBranch)

	if local == remote {
		r.logger.Structured("git_sync", constant.RunnerStatus, "unchanged")

		return false
	}

	r.logger.Structured(
		"git_sync",
		constant.RunnerStatus,
		"changed",
		constant.RunnerLocal,
		local,
		constant.RunnerRemote,
		remote,
	)
	r.gitReset(x)

	return true
}
