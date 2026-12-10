package mock_client

import "context"

func (c *Client) Play(
	_ context.Context,
	sessionIdentifier string,
	itemIdentifiers []string,
	playCommand string,
	startPositionTicks int64,
) error {
	return c.Failure
}
