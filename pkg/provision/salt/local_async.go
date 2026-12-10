package salt

import "context"

func (c *Client) LocalAsync(
	x context.Context,
	target string,
	function string,
	a []string,
) (string, error) {
	return c.basic.LocalClientAsync(x, target, function, a)
}
