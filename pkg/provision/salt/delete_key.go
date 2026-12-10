package salt

import "context"

func (c *Client) DeleteKey(
	x context.Context,
	minion string,
) ([]string, error) {
	return c.basic.DeleteKey(x, minion)
}
