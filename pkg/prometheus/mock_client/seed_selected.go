package mock_client

func (c *Client) SeedSelected(
	query string,
	metrics ...string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.selected[query] = metrics
}
