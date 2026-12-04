package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) setStatement() *node.Node {
	result := nodeAt(
		p.expect(constant.TokenKindName, constant.TagSet),
		constant.NodeKindAssign,
	)
	result.Target = p.assignTarget()

	if !p.isOperator(constant.AssignSign) {
		p.fail("block set not supported")
	}

	p.next()
	result.Expression = p.tuple(false, p.conditional)

	return result
}
