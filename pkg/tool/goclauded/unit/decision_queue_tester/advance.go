package decision_queue_tester

import "time"

func (o *Tester) Advance(d time.Duration) {
	o.store.Advance(d)
}
