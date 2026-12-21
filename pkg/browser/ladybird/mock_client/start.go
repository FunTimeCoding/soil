package mock_client

import "context"

func (c *Client) Start(context.Context) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.setup == nil {
		return
	}

	c.subscribed = append(c.subscribed, c.setup.Events...)
	c.preloads = append(c.preloads, c.setup.Preloads...)
}
