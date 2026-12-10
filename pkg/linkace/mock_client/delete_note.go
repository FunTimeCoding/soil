package mock_client

import "context"

func (c *Client) DeleteNote(context.Context, int) error {
	return c.Failure
}
