package mock_client

import "context"

func (c *Client) Subscribe(context.Context, ...string) error {
	return nil
}
