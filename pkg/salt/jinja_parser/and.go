package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) and() *expression.Expression {
	start := p.current()
	result := p.not()

	for p.isName(constant.KeywordConjunction) {
		p.next()
		result = positionedExpression(
			start,
			constant.ExpressionKindAnd,
			result,
			p.not(),
		)
	}

	return result
}
