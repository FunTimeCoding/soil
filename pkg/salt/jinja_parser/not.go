package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) not() *expression.Expression {
	if !p.isName(constant.KeywordNegation) {
		return p.compare()
	}

	return positionedExpression(p.next(), constant.ExpressionKindNot, p.not())
}
