package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/update"
)

func (r *Runner) pull(x context.Context) *update.Result {
	r.gitClean()
	r.gitFetch(x)
	local := r.gitRevision(x, "HEAD")
	remote := r.gitRevision(x, constant.RunnerRemoteBranch)

	if local == remote {
		r.logger.Structured("sync", constant.RunnerStatus, "unchanged")

		return update.NewResult()
	}

	r.logger.Structured(
		"sync",
		constant.RunnerStatus,
		"changed",
		constant.RunnerLocal,
		local,
		constant.RunnerRemote,
		remote,
	)
	diff := r.gitDiffLog(x, local, remote)
	r.gitReset(x)
	u := update.NewResult()
	u.Changed = true
	u.Diff = diff

	return u
}
