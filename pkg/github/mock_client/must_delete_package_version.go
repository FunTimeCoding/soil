package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeletePackageVersion(
	x context.Context,
	packageName string,
	versionIdentifier int64,
) {
	errors.Panic(c.DeletePackageVersion(x, packageName, versionIdentifier))
}
