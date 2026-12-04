package client

func (c *Client) WithScope(scope string) *Client {
	c.scope = scope

	return c
}
