package apply_runner

import "context"

func (r *Runner) syncKeys(x context.Context) []error {
	if e := r.keySync(x); e != nil {
		return []error{e}
	}

	return nil
}
