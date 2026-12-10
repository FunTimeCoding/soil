package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Whoami(context.Context) (*response.User, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return response.NewUser(), nil
}
