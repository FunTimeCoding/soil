package aptly

import (
	"context"
	"github.com/funtimecoding/soil/pkg/semantic_version"
)

func (c *Client) Versions(
	x context.Context,
	repository string,
	name string,
) ([]string, error) {
	packages, e := c.Packages(x, repository)

	if e != nil {
		return nil, e
	}

	result := PackageVersions(packages, name)
	semantic_version.SortDescending(result)

	return result, nil
}
