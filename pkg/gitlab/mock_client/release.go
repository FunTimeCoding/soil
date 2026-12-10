package mock_client

func (c *Client) Release(method any) {
	c.failures.Release(method)
}
