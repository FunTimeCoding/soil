package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustDomain(
	x context.Context,
	name string,
) *proxmox.Domain {
	result, e := c.Domain(x, name)
	errors.PanicOnError(e)

	return result
}
