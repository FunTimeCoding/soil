package mock_client

func (c *Client) Upload(
	directory string,
	_ string,
) error {
	c.uploaded = append(c.uploaded, directory)

	return c.fail
}
