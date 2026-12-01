package iterm

func (c *Client) Close() {
	c.requester.Close()
}
