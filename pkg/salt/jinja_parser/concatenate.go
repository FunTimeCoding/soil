package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) concatenate() *expression.Expression {
	start := p.current()
	items := []*expression.Expression{p.multiplicative()}

	for p.isOperator(constant.ConcatenateTilde) {
		p.next()
		items = append(items, p.multiplicative())
	}

	if len(items) == 1 {
		return items[0]
	}

	return positionedExpression(
		start,
		constant.ExpressionKindConcatenate,
		items...)
}
