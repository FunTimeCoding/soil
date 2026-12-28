package pushover

func (c *Client) WithPriority(p int) *Client {
	c.priority = p

	return c
}
