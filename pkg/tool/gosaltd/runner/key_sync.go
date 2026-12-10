package runner

import "context"

func (r *Runner) keySync() error {
	return r.guard.Attempt(
		context.Background(),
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

					if _, f := r.salt.DeleteKey(y, m); f != nil {
						return f
					}
				}
			}

			for _, m := range keys.MinionsPre {
				r.logger.Structured("key_accept", "minion", m)

				if _, f := r.salt.AcceptKey(y, m); f != nil {
					return f
				}
			}

			return nil
		},
	)
}
