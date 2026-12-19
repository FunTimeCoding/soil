package runner

import "context"

func (r *Runner) gitFetch() {
	c := r.newRun()
	c.Directory = r.cloneDirectory
	c.Start(context.Background(), "git", "fetch", "origin")
}
