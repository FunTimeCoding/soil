package mock_client

func (c *Client) SetAnswered(f func()) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.answered = f
}
