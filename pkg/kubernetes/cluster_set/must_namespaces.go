package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/namespace"
)

func (s *Set) MustNamespaces(x context.Context, f *filter.Filter) []*namespace.Namespace {
	result, e := s.Namespaces(x, f)
	errors.Panic(e)

	return result
}
