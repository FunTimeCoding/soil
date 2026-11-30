package mock_client

func (c *Client) ProvideBlank(identifier string) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.provided = append(c.provided, identifier)

	return nil
}
