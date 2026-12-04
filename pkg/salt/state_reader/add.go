package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
	"slices"
)

func (r *Reader) add(
	kind constant.EdgeKind,
	owner string,
	target string,
	guards []*guard.Guard,
	number int,
) *edge.Edge {
	result := edge.New(kind, owner, target, slices.Clone(guards), number)
	r.edges = append(r.edges, result)

	return result
}
