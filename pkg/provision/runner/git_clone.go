package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
)

func (r *Runner) gitClone(x context.Context) {
	if system.DirectoryExists(r.cloneDirectory) && r.validRepository(x) {
		r.gitConfigure(x)
		r.gitClean()
		r.gitFetch(x)
		r.gitReset(x)

		return
	}

	r.logger.Structured("git_clone", "repository", r.repository)
	r.installClone(r.stageClone(x))
	r.gitConfigure(x)
}
