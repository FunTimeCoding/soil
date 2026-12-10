package mock_client

import "context"

func (c *Client) PlaybackCommand(
	_ context.Context,
	sessionIdentifier string,
	command string,
	seekPositionTicks int64,
) error {
	return c.Failure
}
