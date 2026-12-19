package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Clusters(x context.Context) ([]*cluster.Cluster, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Cluster, bool, error) {
			result, _, f := c.client.VirtualizationAPI.VirtualizationClustersList(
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

	return cluster.NewSlice(rows), nil
}
