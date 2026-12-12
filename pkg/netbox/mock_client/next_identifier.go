package mock_client

func (c *Client) nextIdentifier() int64 {
	c.identifier++

	return c.identifier
}
