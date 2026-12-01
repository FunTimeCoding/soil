package fritz

func (c *Client) Close() {
	c.requester.Close()
}
