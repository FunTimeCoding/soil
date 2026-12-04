package mock_client

func (c *Client) SetStream(b []byte) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.stream = append([]byte(nil), b...)
}
