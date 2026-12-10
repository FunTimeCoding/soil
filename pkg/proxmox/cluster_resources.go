package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) ClusterResources(
	x context.Context,
	filters ...string,
) (proxmox.ClusterResources, error) {
	cluster, e := c.Cluster(x)

	if e != nil {
		return nil, e
	}

	return cluster.Resources(x, filters...)
}
