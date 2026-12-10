package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) LatestEvent(
	_ context.Context,
	_ string,
	_ string,
) (*response.Event, error) {
	return nil, c.Failure
}
