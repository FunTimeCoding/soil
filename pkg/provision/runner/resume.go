package runner

import "context"

func (r *Runner) Resume(x context.Context) error {
	if e := r.lift(x); e != nil {
		return e
	}

	r.logger.Structured("apply_resumed")

	select {
	case r.resumed <- struct{}{}:
	default:
	}

	return nil
}
