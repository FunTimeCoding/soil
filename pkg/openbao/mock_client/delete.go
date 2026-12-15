package mock_client

import "context"

func (c *Client) Delete(
	_ context.Context,
	path string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if c.failWrite != nil {
		return c.failWrite
	}

	delete(c.secrets, path)

	return nil
}
