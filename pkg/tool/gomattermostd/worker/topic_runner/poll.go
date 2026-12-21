package topic_runner

import "context"

func (r *Runner) poll(x context.Context) []error {
	if e := r.run(x); e != nil {
		return []error{e}
	}

	return nil
}
