package operation_clock

func (c *Clock) Close() {
	c.cancel()
	c.started.Do(func() { close(c.finished) })
	<-c.finished
}
