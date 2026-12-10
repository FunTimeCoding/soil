package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
)

func (c *Client) Clusters(context.Context) ([]*cluster.Cluster, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
