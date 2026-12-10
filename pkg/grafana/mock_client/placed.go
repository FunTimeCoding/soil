package mock_client

func (c *Client) Placed(identifier string) string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.placed[identifier]
}
