package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/technitium/key"
)

func (c *Client) MustSetKeys(x context.Context, v []*key.Key) {
	errors.PanicOnError(c.SetKeys(x, v))
}
