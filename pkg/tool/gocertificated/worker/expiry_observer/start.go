package expiry_observer

func (o *Observer) Start() {
	o.clock.Start()
}
