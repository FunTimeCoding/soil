package assistant

func (c *Client) Close() {
	c.supervisor.Close()
}
