package mock_client

func (c *Client) Closed() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.closed
}
