package store_tester

import "time"

func (o *Tester) SetClock(at time.Time) {
	o.clock.Set(at)
}
