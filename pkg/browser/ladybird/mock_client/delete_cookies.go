package mock_client

func (c *Client) DeleteCookies(context string) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	v, e := c.find(context)

	if e != nil {
		return e
	}

	c.cleared = append(c.cleared, v.Locator)

	return nil
}
