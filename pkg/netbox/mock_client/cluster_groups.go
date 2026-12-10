package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_group"
)

func (c *Client) ClusterGroups(context.Context) ([]*cluster_group.Group, error) {
	return nil, c.Failure
}
