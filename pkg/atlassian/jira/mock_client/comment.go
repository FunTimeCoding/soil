package mock_client

import "context"

func (c *Client) Comment(
	context.Context,
	string,
	string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
