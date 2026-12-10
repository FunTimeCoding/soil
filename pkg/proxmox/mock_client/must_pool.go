package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustPool(
	x context.Context,
	name string,
) *proxmox.Pool {
	result, e := c.Pool(x, name)
	errors.PanicOnError(e)

	return result
}
