package mock_client

func (c *Client) StatusHook(f func()) {
	c.statusHook = f
}
