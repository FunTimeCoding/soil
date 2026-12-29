package mock_client

func (c *Client) begin() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.running++
	c.Overlap = c.Overlap || c.running > 1
}
