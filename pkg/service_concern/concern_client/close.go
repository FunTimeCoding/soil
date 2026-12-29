package concern_client

func (c *Client) Close() {
	c.requester.Close()
}
