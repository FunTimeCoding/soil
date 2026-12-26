package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/delete_operation"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
)

func (c *Client) DeleteEvent(x context.Context, f *filter.Filter) error {
	if !f.ContainsCluster(c.cluster) {
		return nil
	}

	for _, n := range f.Namespaces {
		for _, a := range f.Names {
			if e := delete_operation.Event(c.client, x, n, a); e != nil {
				return e
			}
		}
	}

	return nil
}
