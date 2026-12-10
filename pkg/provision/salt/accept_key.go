package salt

import "context"

func (c *Client) AcceptKey(
	x context.Context,
	minion string,
) ([]string, error) {
	return c.basic.AcceptKey(x, minion)
}
