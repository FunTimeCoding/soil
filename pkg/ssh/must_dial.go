package ssh

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDial(x context.Context) *Client {
	errors.Panic(c.Dial(x))

	return c
}
