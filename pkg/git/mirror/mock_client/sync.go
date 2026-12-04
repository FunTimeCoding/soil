package mock_client

import "context"

func (c *Client) Sync(context.Context) error {
	c.Syncs++

	if c.Failure != nil {
		return c.Failure
	}

	if c.Refusal != nil {
		return c.Refusal
	}

	for _, hash := range c.ancestors(c.branch) {
		c.commits[hash].local = true
	}

	c.head = c.branch

	return nil
}
