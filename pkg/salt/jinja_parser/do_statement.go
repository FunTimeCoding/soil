package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) doStatement() *node.Node {
	result := nodeAt(
		p.expect(constant.TokenKindName, constant.TagDo),
		constant.NodeKindExpressionStatement,
	)
	result.Expression = p.tuple(false, p.conditional)

	return result
}
