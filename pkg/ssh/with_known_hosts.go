package ssh

func (c *Client) WithKnownHosts(path string) *Client {
	c.knownHosts = path

	return c
}
