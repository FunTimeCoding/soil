package mock_client

func (c *Client) ReadHook(f func()) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.readHook = f
}
