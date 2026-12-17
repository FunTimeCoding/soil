package mock_client

import "context"

func (c *Client) AllMetrics(x context.Context) ([]string, error) {
	return nil, c.Failure
}
