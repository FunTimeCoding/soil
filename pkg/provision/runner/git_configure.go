package runner

import "context"

func (r *Runner) gitConfigure(x context.Context) {
	c := r.newRun()
	c.Directory = r.cloneDirectory
	c.Start(context.WithoutCancel(x), "git", "config", "core.filemode", "false")
}
