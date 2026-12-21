package topic_runner

import "context"

func (r *Runner) RunNow(x context.Context) error {
	return r.run(x)
}
