package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/token"
)

func (p *Parser) openOutput(
	output *node.Node,
	body *[]*node.Node,
	t *token.Token,
) *node.Node {
	if output != nil {
		return output
	}

	result := positionedNode(t, constant.NodeKindOutput)
	*body = append(*body, result)

	return result
}
