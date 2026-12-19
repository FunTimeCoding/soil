package runner

import "context"

func (r *Runner) gitConfigure() {
	c := r.newRun()
	c.Directory = r.cloneDirectory
	c.Start(context.Background(), "git", "config", "core.filemode", "false")
}
