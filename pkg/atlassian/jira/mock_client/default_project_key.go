package mock_client

func (c *Client) DefaultProjectKey() string {
	if c.projectKey == "" {
		panic("default project key not set")
	}

	return c.projectKey
}
