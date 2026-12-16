package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) unary(filtered bool) *expression.Expression {
	var result *expression.Expression

	switch {
	case p.isOperator(constant.MinusSign):
		result = positionedExpression(
			p.next(),
			constant.ExpressionKindNeg,
			p.unary(false),
		)
	case p.isOperator(constant.PlusSign):
		result = positionedExpression(
			p.next(),
			constant.ExpressionKindPositive,
			p.unary(false),
		)
	default:
		result = p.primary()
	}

	result = p.postfix(result)

	if filtered {
		result = p.filterChain(result)
	}

	return result
}
