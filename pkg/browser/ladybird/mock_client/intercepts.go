package mock_client

func (c *Client) Intercepts() int {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return len(c.intercepts)
}
