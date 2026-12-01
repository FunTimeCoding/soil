package sublime

func (c *Client) Close() {
	c.requester.Close()
}
