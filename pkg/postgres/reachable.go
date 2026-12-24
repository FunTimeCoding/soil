package postgres

import "context"

func (c *Client) Reachable(x context.Context) error {
	p, e := c.open(x)

	if e != nil {
		return e
	}

	return p.Ping(x)
}
