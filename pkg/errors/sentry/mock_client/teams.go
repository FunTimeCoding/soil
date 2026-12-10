package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Teams(
	_ context.Context,
	_ string,
) ([]response.Team, error) {
	return nil, c.Failure
}
