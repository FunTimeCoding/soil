package gitlab

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab/constant"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

func (c *Client) PackageVersions(
	x context.Context,
	project int64,
	name string,
) ([]string, error) {
	packages, _, e := c.client.Packages.ListProjectPackages(
		project,
		&gitlab.ListProjectPackagesOptions{
			PerPage:     constant.PageLimit,
			PackageName: new(name),
			OrderBy:     new(constant.CreatedOrder),
			Sort:        new(constant.Descending),
		},
		gitlab.WithContext(x),
	)

	if e != nil {
		return nil, wrapError(e)
	}

	var result []string

	for _, p := range packages {
		if p.Name == name {
			result = append(result, p.Version)
		}
	}

	return result, nil
}
