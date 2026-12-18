package mock_client

import "context"

func (c *Client) Packages(context.Context, string) ([]string, error) {
	return nil, c.fail
}
