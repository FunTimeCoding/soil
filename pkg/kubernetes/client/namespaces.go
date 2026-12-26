package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/list"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/namespace"
)

func (c *Client) Namespaces(x context.Context, f *filter.Filter) ([]*namespace.Namespace, error) {
	if f != nil && !f.ContainsCluster(c.cluster) {
		return nil, nil
	}

	v, e := list.Namespace(c.client, x)

	if e != nil {
		return nil, e
	}

	var result []*namespace.Namespace

	for _, n := range v {
		if f == nil || f.ContainsNamespace(n.Name) {
			result = append(result, namespace.New(&n, c.cluster))
		}
	}

	return result, nil
}
