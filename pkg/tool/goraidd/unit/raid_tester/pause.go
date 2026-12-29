package raid_tester

import "time"

func (o *Tester) Pause(minutes int) {
	o.time = o.time.Add(time.Duration(minutes) * time.Minute)
}
