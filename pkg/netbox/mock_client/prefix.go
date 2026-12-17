package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
	"github.com/funtimecoding/soil/pkg/netbox/types/prefix_query"
)

func (c *Client) Prefix(
	_ context.Context,
	_ *prefix_query.Query,
) (*prefix.Prefix, error) {
	return nil, c.Failure
}
