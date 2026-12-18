package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/github/image"
	"github.com/funtimecoding/soil/pkg/github/refusal"
)

func (c *Client) PackageVersions(x context.Context, packageName string) ([]*image.Image, error) {
	result, _, e := c.client.Users.ListPackageVersions(
		x,
		constant.ContainerPackageType,
		packageName,
		nil,
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return image.NewSlice(result), nil
}
