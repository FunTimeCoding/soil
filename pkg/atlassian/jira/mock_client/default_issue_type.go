package mock_client

func (c *Client) DefaultIssueType() string {
	if c.issueType == "" {
		panic("default issue type not set")
	}

	return c.issueType
}
