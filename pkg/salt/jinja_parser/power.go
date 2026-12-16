package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) power() *expression.Expression {
	start := p.current()
	result := p.unary(true)

	for p.isOperator(constant.DoubleStar) {
		p.next()
		result = positionedExpression(
			start,
			constant.ExpressionKindPow,
			result,
			p.unary(true),
		)
	}

	return result
}
