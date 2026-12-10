package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
)

func (c *Client) ClusterTypes(context.Context) ([]*cluster_type.Type, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
