package inspection_observer

import "context"

func (o *Observer) tick(x context.Context) []error {
	inspections, failures := o.round(x)
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.last = inspections

	return failures
}
