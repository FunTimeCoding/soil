package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) or() *expression.Expression {
	start := p.current()
	result := p.and()

	for p.isName(constant.KeywordOr) {
		p.next()
		result = at(start, constant.ExpressionKindOr, result, p.and())
	}

	return result
}
