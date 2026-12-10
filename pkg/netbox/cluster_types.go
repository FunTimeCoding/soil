package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ClusterTypes(x context.Context) ([]*cluster_type.Type, error) {
	result, _, e := c.client.VirtualizationAPI.VirtualizationClusterTypesList(
		x,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return cluster_type.NewSlice(result.Results), nil
}
