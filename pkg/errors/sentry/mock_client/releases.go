package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Releases(
	_ context.Context,
	_ string,
	_ string,
	_ int,
) ([]response.Release, error) {
	return nil, c.Failure
}
