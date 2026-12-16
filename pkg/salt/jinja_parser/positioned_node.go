package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/token"
)

func positionedNode(
	t *token.Token,
	kind constant.NodeKind,
) *node.Node {
	return node.New(kind, t.Line, t.Column)
}
