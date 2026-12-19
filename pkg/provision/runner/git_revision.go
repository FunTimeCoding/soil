package runner

import (
	"context"
	"strings"
)

func (r *Runner) gitRevision(reference string) string {
	c := r.newRun()
	c.Directory = r.cloneDirectory
	c.Start(context.Background(), "git", "rev-parse", reference)

	return strings.TrimSpace(c.OutputString)
}
