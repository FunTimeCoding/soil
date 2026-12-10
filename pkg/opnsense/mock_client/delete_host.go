package mock_client

import "context"

func (c *Client) DeleteHost(
	_ context.Context,
	identifier string,
) error {
	c.record("DeleteHost", identifier)

	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
