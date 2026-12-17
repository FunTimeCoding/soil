package mock_client

import "context"

func (c *Client) Version(x context.Context) (string, error) {
	if c.Failure != nil {
		return "", c.Failure
	}

	return c.Release, nil
}
