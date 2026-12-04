package mock_client

func (c *Client) Close() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, s := range c.Shells {
		s.Close()
	}

	c.Closed++
}
