package pushover

func (c *Client) Close() {
	c.requester.Close()
}
