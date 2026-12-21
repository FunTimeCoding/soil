package topic_runner

import "context"

func (r *Runner) run(x context.Context) error {
	return r.guard.Attempt(
		x,
		func(y context.Context) error {
			if e := r.initialize(y); e != nil {
				return e
			}

			if e := r.refreshCache(y); e != nil {
				return e
			}

			for _, name := range r.configuration.Channels {
				if f := r.processChannel(y, name); f != nil {
					return f
				}
			}

			return nil
		},
	)
}
