package reply_consumer

func (c *Consumer) Start() {
	c.start.Do(func() { go c.loop() })
}
