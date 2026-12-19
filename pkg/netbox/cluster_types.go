package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ClusterTypes(x context.Context) ([]*cluster_type.Type, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ClusterType, bool, error) {
			result, _, f := c.client.VirtualizationAPI.VirtualizationClusterTypesList(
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

	return cluster_type.NewSlice(rows), nil
}
