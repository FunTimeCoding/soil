package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
)

func (c *Client) MustLease(
	x context.Context,
	namespace string,
	name string,
) *lease.Lease {
	result, e := c.Lease(x, namespace, name)
	errors.PanicOnError(e)

	return result
}
