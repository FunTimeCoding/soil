package reply_consumer

func (c *Consumer) Close() {
	c.scope.Cancel()
	c.start.Do(func() { close(c.done) })
	<-c.done
}
