package patrol

import "context"

func (c *Client) Reachable(x context.Context) error {
	s, e := c.dial(x)

	if e != nil {
		return e
	}

	s.Close()

	return nil
}
