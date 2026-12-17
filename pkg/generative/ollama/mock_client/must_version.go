package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustVersion(x context.Context) string {
	result, e := c.Version(x)
	errors.PanicOnError(e)

	return result
}
