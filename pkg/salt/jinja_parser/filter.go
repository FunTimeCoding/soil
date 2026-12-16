package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) filter(node *expression.Expression) *expression.Expression {
	for p.isOperator(constant.FilterPipe) {
		p.next()
		t := p.current()
		result := positionedExpression(t, constant.ExpressionKindFilter, node)
		result.Name = p.dottedName()

		if p.isOperator(constant.ParenOpen) {
			p.callArguments(result)
		}

		node = result
	}

	return node
}
