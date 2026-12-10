package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustNode(
	x context.Context,
	name string,
) *proxmox.Node {
	result, e := c.Node(x, name)
	errors.PanicOnError(e)

	return result
}
