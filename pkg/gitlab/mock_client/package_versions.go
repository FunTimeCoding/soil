package mock_client

import (
	"context"
	"slices"
)

func (c *Client) PackageVersions(
	_ context.Context,
	_ int64,
	name string,
) ([]string, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	return slices.Clone(c.packageVersions[name]), nil
}
