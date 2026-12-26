package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/pod"
)

func (s *Set) Pods(x context.Context, f *filter.Filter) ([]*pod.Pod, error) {
	var result []*pod.Pod

	for _, c := range s.members() {
		v, e := c.Pods(x, f)

		if e != nil {
			return nil, e
		}

		result = append(result, v...)
	}

	return result, nil
}
