package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustConfiguration(x context.Context) map[string]string {
	result, e := c.Configuration(x)
	errors.PanicOnError(e)

	return result
}
