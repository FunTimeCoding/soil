package instance_client

func (c *Client[C]) Close() {
	c.guard.Close()
	c.client.Close()
}
