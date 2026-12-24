package telegram

import "context"

func (c *Client) Start(x context.Context) {
	y := c.scope.Open(x)
	c.running.Go(func() { c.bot.Start(y) })
}
