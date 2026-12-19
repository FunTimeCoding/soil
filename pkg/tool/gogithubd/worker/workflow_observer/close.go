package workflow_observer

func (o *Observer) Close() {
	o.clock.Close()
}
