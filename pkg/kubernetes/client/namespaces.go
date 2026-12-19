package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/list"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/namespace"
)

func (c *Client) Namespaces(x context.Context, f *filter.Filter) ([]*namespace.Namespace, error) {
	var result []*namespace.Namespace

	for _, l := range c.selectClients(f) {
		v, e := list.Namespace(l.client, x)

		if e != nil {
			return nil, e
		}

		for _, n := range v {
			if f == nil || f.ContainsNamespace(n.Name) {
				result = append(result, namespace.New(&n, l.cluster))
			}
		}
	}

	return result, nil
}
