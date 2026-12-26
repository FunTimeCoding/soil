package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/node"
)

func (s *Set) Nodes(x context.Context) ([]*node.Node, error) {
	var result []*node.Node

	for _, c := range s.members() {
		v, e := c.Nodes(x)

		if e != nil {
			return nil, e
		}

		result = append(result, v...)
	}

	return result, nil
}
