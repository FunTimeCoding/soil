package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (s *Set) Events(
	x context.Context,
	f *filter.Filter,
	limit int,
	fieldSelector string,
) ([]*event.Event, error) {
	var result []*event.Event

	for _, c := range s.members() {
		v, e := c.Events(x, f, limit, fieldSelector)

		if e != nil {
			return nil, e
		}

		result = append(result, v...)
	}

	return event.Sort(result), nil
}
