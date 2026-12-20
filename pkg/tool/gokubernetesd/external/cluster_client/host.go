package cluster_client

func (c *Client) Host() string {
	if c.configuration == nil {
		return ""
	}

	return c.configuration.Host
}
