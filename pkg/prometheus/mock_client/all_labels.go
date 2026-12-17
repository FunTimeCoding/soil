package mock_client

import "context"

func (c *Client) AllLabels(x context.Context) ([]string, error) {
	return nil, c.Failure
}
