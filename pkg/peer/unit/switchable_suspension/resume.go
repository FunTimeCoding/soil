package switchable_suspension

import "time"

func (d *Suspension) Resume(at time.Time) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.suspended = false
	d.resumed = at
}
