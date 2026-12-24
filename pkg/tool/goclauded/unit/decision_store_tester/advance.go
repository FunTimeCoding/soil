package decision_store_tester

import "time"

func (o *Tester) Advance(d time.Duration) {
	o.clock.Advance(d)
}
