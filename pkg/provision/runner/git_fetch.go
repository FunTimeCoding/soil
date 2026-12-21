package runner

import "context"

func (r *Runner) gitFetch(x context.Context) {
	c := r.newRun()
	c.Directory = r.cloneDirectory
	c.Start(x, "git", "fetch", "origin")
}
