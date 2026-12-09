package mock_client

func (c *Client) HomeDashboard() string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.home
}
