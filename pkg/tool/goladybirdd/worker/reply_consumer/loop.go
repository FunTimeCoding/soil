package reply_consumer

func (c *Consumer) loop() {
	defer close(c.done)

	for {
		select {
		case <-c.stop:
			return
		case r := <-c.queue:
			c.recovery.Run(func() { c.settle(c.handle(c.context, r)) })
		}
	}
}
