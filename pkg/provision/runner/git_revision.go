package runner

import (
	"context"
	"strings"
)

func (r *Runner) gitRevision(x context.Context, reference string) string {
	c := r.newRun()
	c.Directory = r.cloneDirectory
	c.Start(x, "git", "rev-parse", reference)

	return strings.TrimSpace(c.OutputString)
}
