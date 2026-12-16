package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) assignmentStatement() *node.Node {
	result := positionedNode(
		p.expect(constant.TokenKindName, constant.TagAssignment),
		constant.NodeKindAssignment,
	)
	result.Target = p.assignTarget()

	if !p.isOperator(constant.AssignSign) {
		p.fail("block set not supported")
	}

	p.next()
	result.Expression = p.tuple(false, p.conditional)

	return result
}
