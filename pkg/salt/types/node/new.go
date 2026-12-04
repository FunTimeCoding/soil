package node

import "github.com/funtimecoding/soil/pkg/salt/constant"

func New(
	kind constant.NodeKind,
	line int,
	column int,
) *Node {
	return &Node{Kind: kind, Line: line, Column: column}
}
