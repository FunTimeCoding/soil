package sentry

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Projects(x context.Context) ([]response.Project, error) {
	return readAll[response.Project](x, c.basic, "projects", nil)
}
