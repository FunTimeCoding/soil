package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Cluster(
	x context.Context,
	n string,
) (*cluster.Cluster, error) {
	listed, _, e := c.client.VirtualizationAPI.VirtualizationClustersList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		cluster.NewSlice(listed.Results),
		n,
		func(v *cluster.Cluster) string { return v.Name },
		constant.ClusterKind,
	)
}
