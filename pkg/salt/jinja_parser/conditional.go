package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) conditional() *expression.Expression {
	start := p.current()
	result := p.or()

	for p.isName(constant.KeywordConditional) {
		p.next()
		test := p.or()
		var otherwise *expression.Expression

		if p.isName(constant.KeywordAlternative) {
			p.next()
			otherwise = p.conditional()
		}

		result = positionedExpression(
			start,
			constant.ExpressionKindCondExpr,
			test,
			result,
			otherwise,
		)
	}

	return result
}
