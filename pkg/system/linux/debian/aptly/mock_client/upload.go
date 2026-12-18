package mock_client

import "context"

func (c *Client) Upload(
	_ context.Context,
	directory string,
	_ string,
) error {
	c.uploaded = append(c.uploaded, directory)

	return c.fail
}
