package postgres

func (c *Client) Close() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.closed = true

	if c.pool != nil {
		c.pool.Close()
	}
}
