package mock_client

import "context"

func (c *Client) QueryVector(x context.Context, _ string) (float64, error) {
	return 0, c.Failure
}
