package mock_client

import "context"

func (c *Client) SetVolume(
	_ context.Context,
	sessionIdentifier string,
	level int,
) error {
	return c.Failure
}
