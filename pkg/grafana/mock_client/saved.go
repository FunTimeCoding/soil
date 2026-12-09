package mock_client

func (c *Client) Saved(identifier string) map[string]any {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.dashboards[identifier]
}
