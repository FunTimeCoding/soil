package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
	"github.com/funtimecoding/soil/pkg/netbox/types/prefix_query"
)

func (c *Client) MustPrefix(
	x context.Context,
	q *prefix_query.Query,
) *prefix.Prefix {
	result, e := c.Prefix(x, q)
	errors.PanicOnError(e)

	return result
}
