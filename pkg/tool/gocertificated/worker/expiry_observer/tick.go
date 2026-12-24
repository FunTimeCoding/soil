package expiry_observer

import "context"

func (o *Observer) tick(x context.Context) []error {
	live, e := o.live(x)

	if e != nil {
		return []error{e}
	}

	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.records = live

	return nil
}
