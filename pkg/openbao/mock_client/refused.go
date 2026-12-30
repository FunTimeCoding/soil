package mock_client

func (c *Client) refused() error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failWrite
}
