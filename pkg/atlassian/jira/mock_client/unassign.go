package mock_client

func (c *Client) Unassign(key string) error {
	if c.Failure != nil {
		return c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return e
	}

	i, e := c.Issue(key)

	if e != nil {
		return e
	}

	i.Raw.Fields.Assignee = nil

	return nil
}
