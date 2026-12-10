package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Clusters(x context.Context) ([]*cluster.Cluster, error) {
	result, _, e := c.client.VirtualizationAPI.VirtualizationClustersList(
		x,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return cluster.NewSlice(result.Results), nil
}
