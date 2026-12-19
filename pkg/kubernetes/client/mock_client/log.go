package mock_client

import "context"

func (c *Client) Log(
	_ context.Context,
	_ string,
	_ string,
	_ string,
) (string, error) {
	return "", c.Failure
}
