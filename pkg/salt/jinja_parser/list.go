package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) list() *expression.Expression {
	start := p.expect(constant.TokenKindOperator, constant.BracketOpen)
	var items []*expression.Expression

	for !p.isOperator(constant.BracketClose) {
		if len(items) > 0 {
			p.expect(constant.TokenKindOperator, constant.CommaSign)
		}

		if p.isOperator(constant.BracketClose) {
			break
		}

		items = append(items, p.conditional())
	}

	p.expect(constant.TokenKindOperator, constant.BracketClose)

	return positionedExpression(start, constant.ExpressionKindList, items...)
}
