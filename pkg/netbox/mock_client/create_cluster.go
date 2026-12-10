package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) CreateCluster(
	_ context.Context,
	_ string,
	_ *cluster_type.Type,
	_ *site.Site,
) (*cluster.Cluster, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
