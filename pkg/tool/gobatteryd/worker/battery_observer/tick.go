package battery_observer

import "context"

func (o *Observer) tick(x context.Context) []error {
	p := o.read(x)
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.last = p

	return p.Faults
}
