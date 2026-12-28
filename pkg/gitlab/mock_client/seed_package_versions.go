package mock_client

func (c *Client) SeedPackageVersions(
	name string,
	version ...string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.packageVersions == nil {
		c.packageVersions = map[string][]string{}
	}

	c.packageVersions[name] = version
}
