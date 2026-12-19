package expiry_observer

func (o *Observer) Poll() {
	o.clock.Poll()
}
