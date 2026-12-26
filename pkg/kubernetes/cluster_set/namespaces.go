package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/namespace"
)

func (s *Set) Namespaces(x context.Context, f *filter.Filter) ([]*namespace.Namespace, error) {
	var result []*namespace.Namespace

	for _, c := range s.members() {
		v, e := c.Namespaces(x, f)

		if e != nil {
			return nil, e
		}

		result = append(result, v...)
	}

	return result, nil
}
