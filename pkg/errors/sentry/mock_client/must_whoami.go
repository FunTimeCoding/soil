package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) MustWhoami(x context.Context) *response.User {
	result, e := c.Whoami(x)
	errors.Panic(e)

	return result
}
