package operation_clock

func (c *Clock) WakeSignal(signal <-chan struct{}) *Clock {
	c.wakeSignal = signal

	return c
}
