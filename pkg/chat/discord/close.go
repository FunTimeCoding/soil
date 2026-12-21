package discord

func (c *Client) Close() {
	c.pool.Close()
}
