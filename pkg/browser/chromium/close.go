package chromium

func (c *Client) Close() {
	c.scope.Cancel()
	c.connecting.Lock()

	if c.cancel != nil {
		c.cancel()
		c.allocatorCancel()
		c.cancel = nil
		c.allocatorCancel = nil
	}

	c.connecting.Unlock()
	c.requester.Close()
}
