package alert_observer

func (o *Observer) Close() {
	o.clock.Close()
}
