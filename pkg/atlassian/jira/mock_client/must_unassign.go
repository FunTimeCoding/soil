package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustUnassign(
	x context.Context,
	key string,
) {
	errors.Panic(c.Unassign(x, key))
}
