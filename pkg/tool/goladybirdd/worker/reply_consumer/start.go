package reply_consumer

import "context"

func (c *Consumer) Start(x context.Context) {
	c.start.Do(func() { go c.loop(c.scope.Open(x)) })
}
