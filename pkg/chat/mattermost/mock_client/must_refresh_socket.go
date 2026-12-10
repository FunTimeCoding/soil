package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustRefreshSocket(context.Context) {
	errors.PanicOnError(c.RefreshSocket(context.Background()))
}
