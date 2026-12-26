package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/pod"
)

func (s *Set) MustPods(x context.Context, f *filter.Filter) []*pod.Pod {
	result, e := s.Pods(x, f)
	errors.Panic(e)

	return result
}
