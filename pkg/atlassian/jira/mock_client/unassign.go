package mock_client

import "context"

func (c *Client) Unassign(
	x context.Context,
	key string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return e
	}

	i, e := c.Issue(x, key)

	if e != nil {
		return e
	}

	i.Raw.Fields.Assignee = nil

	return nil
}
