package mock_client

import "context"

func (c *Client) ExecuteSimple(
	_ context.Context,
	_ string,
	_ string,
	_ ...string,
) (string, string, error) {
	return "", "", c.Failure
}
