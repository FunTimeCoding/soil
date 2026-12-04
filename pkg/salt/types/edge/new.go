package edge

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
)

func New(
	kind constant.EdgeKind,
	owner string,
	target string,
	guards []*guard.Guard,
	line int,
) *Edge {
	return &Edge{
		Kind:   kind,
		Owner:  owner,
		Target: target,
		Guards: guards,
		Line:   line,
	}
}
