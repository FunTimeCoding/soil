package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustCluster(x context.Context) *proxmox.Cluster {
	result, e := c.Cluster(x)
	errors.PanicOnError(e)

	return result
}
