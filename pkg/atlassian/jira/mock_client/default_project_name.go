package mock_client

func (c *Client) DefaultProjectName() string {
	if c.projectName == "" {
		panic("default project name not set")
	}

	return c.projectName
}
