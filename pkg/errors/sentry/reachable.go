package sentry

import "context"

func (c *Client) Reachable(x context.Context) error {
	_, e := c.Whoami(x)

	return e
}
