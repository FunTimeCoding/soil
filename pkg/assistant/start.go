package assistant

import "context"

func (c *Client) Start(x context.Context) {
	c.supervisor.Start(x)
}
