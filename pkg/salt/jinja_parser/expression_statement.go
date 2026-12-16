package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) expressionStatement() *node.Node {
	result := positionedNode(
		p.expect(constant.TokenKindName, constant.TagExpressionStatement),
		constant.NodeKindExpressionStatement,
	)
	result.Expression = p.tuple(false, p.conditional)

	return result
}
