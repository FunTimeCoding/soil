package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustNodes(x context.Context) proxmox.NodeStatuses {
	result, e := c.Nodes(x)
	errors.PanicOnError(e)

	return result
}
