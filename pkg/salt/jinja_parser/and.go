package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) and() *expression.Expression {
	start := p.current()
	result := p.not()

	for p.isName(constant.KeywordAnd) {
		p.next()
		result = at(start, constant.ExpressionKindAnd, result, p.not())
	}

	return result
}
