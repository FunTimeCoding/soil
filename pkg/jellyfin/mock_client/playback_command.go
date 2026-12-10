package mock_client

import "context"

func (c *Client) PlaybackCommand(
	_ context.Context,
	sessionIdentifier string,
	command string,
	seekPositionTicks int64,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
