package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustRefreshSocket(x context.Context) {
	errors.Panic(c.RefreshSocket(x))
}
