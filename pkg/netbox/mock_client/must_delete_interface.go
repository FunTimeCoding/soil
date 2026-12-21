package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeleteInterface(
	x context.Context,
	identifier int64,
) {
	errors.Panic(c.DeleteInterface(x, identifier))
}
