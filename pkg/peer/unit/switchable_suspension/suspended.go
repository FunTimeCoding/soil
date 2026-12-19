package switchable_suspension

func (d *Suspension) Suspended() bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	return d.suspended
}
