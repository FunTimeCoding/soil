package mock_client

func (c *Client) Provided() []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return append([]string{}, c.provided...)
}
