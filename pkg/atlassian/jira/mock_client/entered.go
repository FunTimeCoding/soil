package mock_client

func (c *Client) Entered(method any) <-chan struct{} {
	return c.failures.Entered(method)
}
