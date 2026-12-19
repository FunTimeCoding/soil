package switchable_suspension

import "time"

func (d *Suspension) Resumed() time.Time {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	return d.resumed
}
