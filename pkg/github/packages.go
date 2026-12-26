package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/github/container"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/google/go-github/v94/github"
)

func (c *Client) Packages(
	x context.Context,
	user string,
) ([]*container.Container, error) {
	result, _, e := c.client.Users.ListPackages(
		x,
		user,
		&github.PackageListOptions{
			PackageType: new(constant.ContainerPackageType),
		},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return container.NewSlice(result), nil
}
