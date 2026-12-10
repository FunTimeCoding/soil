package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
)

func (c *Client) MustClusterTypes(x context.Context) []*cluster_type.Type {
	result, e := c.ClusterTypes(x)
	errors.PanicOnError(e)

	return result
}
