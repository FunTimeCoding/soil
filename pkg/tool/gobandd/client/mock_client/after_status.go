package mock_client

func (c *Client) AfterStatus(f func()) {
	c.afterStatus = f
}
