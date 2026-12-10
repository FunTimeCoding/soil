package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
)

func (c *Client) MustClusters(x context.Context) []*cluster.Cluster {
	result, e := c.Clusters(x)
	errors.PanicOnError(e)

	return result
}
