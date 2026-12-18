package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/image"
)

func (c *Client) MustPackageVersions(x context.Context, packageName string) []*image.Image {
	result, e := c.PackageVersions(x, packageName)
	errors.PanicOnError(e)

	return result
}
