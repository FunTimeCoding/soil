package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
)

func (s *Set) DeleteEvent(x context.Context, f *filter.Filter) error {
	for _, c := range s.members() {
		if e := c.DeleteEvent(x, f); e != nil {
			return e
		}
	}

	return nil
}
