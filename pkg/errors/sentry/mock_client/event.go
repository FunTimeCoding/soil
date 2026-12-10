package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Event(
	_ context.Context,
	_ string,
	_ string,
	_ string,
) (*response.Event, error) {
	return nil, c.Failure
}
