package band

func (c *Client) Close() {
	c.requester.Close()
	c.pool.Close()
}
