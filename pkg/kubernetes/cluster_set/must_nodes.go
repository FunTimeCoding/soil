package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/node"
)

func (s *Set) MustNodes(x context.Context) []*node.Node {
	result, e := s.Nodes(x)
	errors.Panic(e)

	return result
}
