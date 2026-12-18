package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/release"
)

func (c *Client) Releases(
	_ context.Context,
	_ string,
	_ string,
) ([]*release.Release, error) {
	return nil, c.Failure
}
