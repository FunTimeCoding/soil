package outline_tag

import (
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func New(
	n *node.Node,
	guards []*guard.Guard,
) *Tag {
	return &Tag{Node: n, Guards: guards}
}
