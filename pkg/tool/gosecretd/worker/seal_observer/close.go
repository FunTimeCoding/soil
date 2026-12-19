package seal_observer

func (o *Observer) Close() {
	o.clock.Close()
}
