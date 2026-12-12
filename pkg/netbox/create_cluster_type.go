package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateClusterType(
	x context.Context,
	name string,
) (*cluster_type.Type, error) {
	q := netbox.NewClusterTypeRequest(name, slug(name))
	result, _, e := c.client.VirtualizationAPI.VirtualizationClusterTypesCreate(
		x,
	).ClusterTypeRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return cluster_type.New(result), nil
}
