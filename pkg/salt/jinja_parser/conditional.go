package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) conditional() *expression.Expression {
	start := p.current()
	result := p.or()

	for p.isName(constant.KeywordIf) {
		p.next()
		test := p.or()
		var otherwise *expression.Expression

		if p.isName(constant.KeywordElse) {
			p.next()
			otherwise = p.conditional()
		}

		result = at(
			start,
			constant.ExpressionKindCondExpr,
			test,
			result,
			otherwise,
		)
	}

	return result
}
