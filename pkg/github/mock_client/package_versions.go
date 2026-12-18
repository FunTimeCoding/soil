package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/image"
)

func (c *Client) PackageVersions(_ context.Context, _ string) ([]*image.Image, error) {
	return nil, c.Failure
}
