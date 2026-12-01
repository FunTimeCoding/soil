package mock_client

func (c *Client) CustomerIssuesBasic() error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
