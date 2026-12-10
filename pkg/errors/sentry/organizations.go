package sentry

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Organizations(x context.Context) ([]response.Organization, error) {
	return readAll[response.Organization](x, c.basic, "organizations", nil)
}
