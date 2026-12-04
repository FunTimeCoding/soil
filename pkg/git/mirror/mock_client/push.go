package mock_client

func (c *Client) Push(
	files map[string]string,
	parents ...string,
) string {
	c.branch = c.add(files, parents, false)

	return c.branch
}
