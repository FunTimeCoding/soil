package mock_client

func (c *Client) Cleared() []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return append([]string{}, c.cleared...)
}
