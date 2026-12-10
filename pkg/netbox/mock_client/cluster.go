package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
)

func (c *Client) Cluster(
	_ context.Context,
	_ string,
) (*cluster.Cluster, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
