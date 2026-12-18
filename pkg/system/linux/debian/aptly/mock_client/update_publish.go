package mock_client

import "context"

func (c *Client) UpdatePublish(
	_ context.Context,
	_ string,
	_ string,
) error {
	return c.fail
}
