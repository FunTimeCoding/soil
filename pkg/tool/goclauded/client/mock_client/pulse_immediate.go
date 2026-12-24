package mock_client

import "context"

func (c *Client) PulseImmediate(
	_ context.Context,
	sessionIdentifier string,
	body string,
) (bool, error) {
	return c.recordPulse(sessionIdentifier, body, true)
}
