package runner

import "context"

func (r *Runner) validRepository(x context.Context) bool {
	c := r.newRun().NoPanic()
	c.Directory = r.cloneDirectory
	c.Start(x, "git", "rev-parse", "--is-inside-work-tree")

	return c.Error == nil
}
