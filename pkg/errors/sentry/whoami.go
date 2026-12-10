package sentry

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Whoami(x context.Context) (*response.User, error) {
	var result response.User

	if e := c.basic.Get(x, "auth", nil, &result); e != nil {
		return nil, e
	}

	return &result, nil
}
