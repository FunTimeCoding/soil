package mock_client

func (c *Client) Offer(
	files map[string]string,
	parents ...string,
) string {
	return c.add(files, parents, false)
}
