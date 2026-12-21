package operation_clock

func (c *Clock) Close() {
	c.scope.Cancel()
	c.started.Do(func() { close(c.finished) })
	<-c.finished
}
