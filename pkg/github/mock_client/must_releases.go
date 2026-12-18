package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/release"
)

func (c *Client) MustReleases(
	x context.Context,
	namespace string,
	repository string,
) []*release.Release {
	result, e := c.Releases(x, namespace, repository)
	errors.PanicOnError(e)

	return result
}
