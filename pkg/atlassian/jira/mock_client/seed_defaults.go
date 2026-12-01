package mock_client

func (c *Client) SeedDefaults(
	projectKey string,
	projectName string,
	issueType string,
) {
	c.projectKey = projectKey
	c.projectName = projectName
	c.issueType = issueType
}
