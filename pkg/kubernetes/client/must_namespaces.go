package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/namespace"
)

func (c *Client) MustNamespaces(x context.Context, f *filter.Filter) []*namespace.Namespace {
	result, e := c.Namespaces(x, f)
	errors.PanicOnError(e)

	return result
}
