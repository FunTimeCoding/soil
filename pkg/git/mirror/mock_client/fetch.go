package mock_client

import "context"

func (c *Client) Fetch(context.Context) error {
	c.Fetches++

	if c.Failure != nil {
		return c.Failure
	}

	for _, o := range c.commits {
		o.local = true
	}

	return nil
}
