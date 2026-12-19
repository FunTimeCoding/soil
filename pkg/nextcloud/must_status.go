package nextcloud

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustStatus(x context.Context) {
	errors.PanicOnError(c.Status(x))
}
