package mock_client

import "context"

func (c *Client) Start(x context.Context) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.started = x
}
