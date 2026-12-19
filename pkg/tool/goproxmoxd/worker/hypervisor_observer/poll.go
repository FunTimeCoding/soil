package hypervisor_observer

func (o *Observer) Poll() {
	o.clock.Poll()
}
