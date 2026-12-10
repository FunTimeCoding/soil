package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Projects(context.Context) ([]response.Project, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.projects, nil
}
