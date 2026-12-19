package seal_observer

import "context"

func (o *Observer) tick(x context.Context) []error {
	o.Poll(x)

	return nil
}
