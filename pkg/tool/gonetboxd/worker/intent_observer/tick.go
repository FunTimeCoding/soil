package intent_observer

import "context"

func (o *Observer) tick(x context.Context) []error {
	v, e := o.intents(x)

	if e != nil {
		return []error{e}
	}

	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.last = v

	return nil
}
