package apply_runner

import "context"

func (r *Runner) keySync(x context.Context) error {
	return r.guard.Attempt(
		x,
		func(y context.Context) error {
			keys, e := r.salt.Keys(y)

			if e != nil {
				return e
			}

			accepted := make(map[string]bool, len(keys.Minions))

			for _, m := range keys.Minions {
				accepted[m] = true
			}

			for _, m := range keys.MinionsDenied {
				if accepted[m] {
					r.logger.Structured("key_delete", "minion", m)

					if _, f := r.salt.DeleteKey(context.WithoutCancel(y), m); f != nil {
						return f
					}
				}
			}

			for _, m := range keys.MinionsPre {
				r.logger.Structured("key_accept", "minion", m)

				if _, f := r.salt.AcceptKey(context.WithoutCancel(y), m); f != nil {
					return f
				}
			}

			return nil
		},
	)
}
