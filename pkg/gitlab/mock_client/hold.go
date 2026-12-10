package mock_client

func (c *Client) Hold(method any) {
	c.failures.Hold(method)
}
