package mock_client

func (c *Client) Subscribed() []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return append([]string{}, c.subscribed...)
}
