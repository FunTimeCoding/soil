package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Cluster(
	x context.Context,
	n string,
) (*cluster.Cluster, error) {
	listed, _, e := c.client.VirtualizationAPI.VirtualizationClustersList(
		x,
	).NameIc([]string{n}).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	result := cluster.NewSlice(listed.Results)

	for _, cl := range result {
		if cl.Name == n {
			return cl, nil
		}
	}

	return nil, not_found.New(constant.ClusterKind, n)
}
