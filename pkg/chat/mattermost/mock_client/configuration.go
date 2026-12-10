package mock_client

import "context"

func (c *Client) Configuration(context.Context) (map[string]string, error) {
	return nil, c.Failure
}
