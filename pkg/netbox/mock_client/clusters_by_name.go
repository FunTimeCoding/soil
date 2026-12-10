package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
)

func (c *Client) ClustersByName(
	_ context.Context,
	_ string,
) ([]*cluster.Cluster, error) {
	return nil, c.Failure
}
