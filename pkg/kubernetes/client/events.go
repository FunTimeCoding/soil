package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/list"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
	"k8s.io/api/core/v1"
)

func (c *Client) Events(
	x context.Context,
	f *filter.Filter,
	limit int,
	fieldSelector string,
) ([]*event.Event, error) {
	if !f.ContainsCluster(c.cluster) {
		return nil, nil
	}

	namespaces := []string{v1.NamespaceAll}

	if len(f.Namespaces) > 0 {
		namespaces = f.Namespaces
	}

	var result []*event.Event

	for _, n := range namespaces {
		v, e := list.Event(c.client, x, n, limit, fieldSelector)

		if e != nil {
			return nil, e
		}

		result = append(result, event.NewSlice(v, c.cluster)...)
	}

	return event.Sort(result), nil
}
