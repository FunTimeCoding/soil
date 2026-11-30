package discord

func (c *Client) Close() {
	c.client.Close(c.context)
	c.pool.Close()
}
