package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustAllLabels(x context.Context) []string {
	result, e := c.AllLabels(x)
	errors.Panic(e)

	return result
}
