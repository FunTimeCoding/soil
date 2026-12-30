package mock_client

func (c *Client) Choices(mount string) int {
	return c.mounted(mount).Choices
}
