package mock_client

import "context"

func (c *Client) DeleteInternet(
	_ context.Context,
	_ int32,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return nil
}
