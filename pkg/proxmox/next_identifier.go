package proxmox

import "context"

func (c *Client) NextIdentifier(x context.Context) (int, error) {
	cluster, e := c.Cluster(x)

	if e != nil {
		return 0, e
	}

	return cluster.NextID(x)
}
