package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ClusterType(
	x context.Context,
	n string,
) (*cluster_type.Type, error) {
	listed, _, e := c.client.VirtualizationAPI.VirtualizationClusterTypesList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		cluster_type.NewSlice(listed.Results),
		n,
		func(v *cluster_type.Type) string { return v.Name },
		constant.ClusterTypeKind,
	)
}
