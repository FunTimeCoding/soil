package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Organizations(context.Context) ([]response.Organization, error) {
	return nil, c.Failure
}
