package backup_observer

func (o *Observer) Poll() {
	o.clock.Poll()
}
