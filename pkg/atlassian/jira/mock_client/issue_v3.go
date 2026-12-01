package mock_client

func (c *Client) IssueV3(key string) error {
	if c.Failure != nil {
		return c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return e
	}

	_, e := c.Issue(key)

	return e
}
