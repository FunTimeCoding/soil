package mock_client

func (c *Client) Calls() []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return append([]string{}, c.calls...)
}
