package runner

import (
	"context"
	"fmt"
)

func (r *Runner) gitDiffLog(
	x context.Context,
	old string,
	new string,
) string {
	c := r.newRun()
	c.Directory = r.cloneDirectory
	c.Start(
		x,
		"git",
		"log",
		"--oneline",
		fmt.Sprintf("%s..%s", old, new),
		"--",
		r.toolPath,
	)

	return c.OutputString
}
