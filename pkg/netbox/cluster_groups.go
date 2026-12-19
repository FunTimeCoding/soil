package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_group"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ClusterGroups(x context.Context) ([]*cluster_group.Group, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ClusterGroup, bool, error) {
			result, _, f := c.client.VirtualizationAPI.VirtualizationClusterGroupsList(
				x,
			).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return cluster_group.NewSlice(rows), nil
}
