package kestra

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kestra/constant"
)

func (c *Client) Namespaces(x context.Context) []string {
	result, r, e := c.client.FlowsAPI.ListDistinctNamespaces(
		x,
		constant.MainTenant,
	).Execute()
	errors.PanicOnWebError(r, e)

	return result
}
