package seal_observer

import "context"

func (o *Observer) Poll(x context.Context) {
	s, e := o.status(x)
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.isReached = e == nil

	if e == nil {
		o.isSealed = s.Sealed
	}
}
