package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_group"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ClusterGroups(x context.Context) ([]*cluster_group.Group, error) {
	result, _, e := c.client.VirtualizationAPI.VirtualizationClusterGroupsList(
		x,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return cluster_group.NewSlice(result.Results), nil
}
