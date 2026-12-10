package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustRefreshSocket(x context.Context) {
	errors.PanicOnError(c.RefreshSocket(x))
}
