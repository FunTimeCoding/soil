package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_group"
)

func (c *Client) MustClusterGroups(x context.Context) []*cluster_group.Group {
	result, e := c.ClusterGroups(x)
	errors.PanicOnError(e)

	return result
}
