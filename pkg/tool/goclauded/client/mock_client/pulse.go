package mock_client

import "context"

func (c *Client) Pulse(
	_ context.Context,
	sessionIdentifier string,
	body string,
) (bool, error) {
	return c.recordPulse(sessionIdentifier, body, false)
}
