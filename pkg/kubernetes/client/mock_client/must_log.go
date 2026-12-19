package mock_client

import "context"

func (c *Client) MustLog(
	_ context.Context,
	_ string,
	_ string,
	_ string,
) string {
	return ""
}
