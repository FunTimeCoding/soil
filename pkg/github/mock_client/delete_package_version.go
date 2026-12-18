package mock_client

import "context"

func (c *Client) DeletePackageVersion(
	_ context.Context,
	_ string,
	_ int64,
) error {
	return c.Failure
}
