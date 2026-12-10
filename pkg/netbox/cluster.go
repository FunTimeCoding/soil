package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
)

func (c *Client) Cluster(
	x context.Context,
	n string,
) (*cluster.Cluster, error) {
	result, e := c.ClustersByName(x, n)

	if e != nil {
		return nil, e
	}

	for _, cl := range result {
		if cl.Name == n {
			return cl, nil
		}
	}

	return nil, not_found.New(constant.ClusterKind, n)
}
