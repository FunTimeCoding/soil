package argocd

import "context"

func (c *Client) Reachable(x context.Context) error {
	_, e := c.Applications(x)

	return e
}
