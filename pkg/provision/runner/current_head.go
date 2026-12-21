package runner

import "context"

func (r *Runner) CurrentHead(x context.Context) string {
	var head string
	r.recovery.RunContext(x, func() { head = r.gitRevision(x, "HEAD") })

	return head
}
