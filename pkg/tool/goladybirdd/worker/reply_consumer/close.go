package reply_consumer

func (c *Consumer) Close() {
	c.close.Do(
		func() {
			close(c.stop)
			c.cancel()
			c.start.Do(func() { close(c.done) })
			<-c.done
		},
	)
}
