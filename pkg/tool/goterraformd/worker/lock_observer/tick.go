package lock_observer

import "context"

func (o *Observer) tick(x context.Context) []error {
	if _, e := o.Observe(x); e != nil {
		return []error{e}
	}

	return nil
}
