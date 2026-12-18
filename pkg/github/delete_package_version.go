package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/github/refusal"
)

func (c *Client) DeletePackageVersion(
	x context.Context,
	packageName string,
	versionIdentifier int64,
) error {
	_, e := c.client.Users.PackageDeleteVersion(
		x,
		"",
		constant.ContainerPackageType,
		packageName,
		versionIdentifier,
	)

	return refusal.Classify(e)
}
