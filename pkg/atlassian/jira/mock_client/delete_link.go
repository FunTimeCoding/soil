package mock_client

import "context"

func (c *Client) DeleteLink(
	_ context.Context,
	_ string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
