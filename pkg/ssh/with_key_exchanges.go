package ssh

func (c *Client) WithKeyExchanges(names ...string) *Client {
	c.keyExchanges = names

	return c
}
