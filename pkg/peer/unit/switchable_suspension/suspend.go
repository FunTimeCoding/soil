package switchable_suspension

func (d *Suspension) Suspend() {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.suspended = true
}
