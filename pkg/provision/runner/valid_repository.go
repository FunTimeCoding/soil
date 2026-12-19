package runner

import "context"

func (r *Runner) validRepository() bool {
	c := r.newRun().NoPanic()
	c.Directory = r.cloneDirectory
	c.Start(context.Background(), "git", "rev-parse", "--is-inside-work-tree")

	return c.Error == nil
}
