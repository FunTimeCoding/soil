package mock_client

func (c *Client) Fail(e error) *Client {
	c.Failure = e

	return c
}
