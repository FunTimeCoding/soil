package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) or() *expression.Expression {
	start := p.current()
	result := p.and()

	for p.isName(constant.KeywordDisjunction) {
		p.next()
		result = positionedExpression(
			start,
			constant.ExpressionKindOr,
			result,
			p.and(),
		)
	}

	return result
}
