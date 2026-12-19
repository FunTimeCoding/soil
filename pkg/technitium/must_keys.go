package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/technitium/key"
)

func (c *Client) MustKeys(x context.Context) []*key.Key {
	result, e := c.Keys(x)
	errors.PanicOnError(e)

	return result
}
