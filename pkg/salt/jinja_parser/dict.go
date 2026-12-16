package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) dict() *expression.Expression {
	start := p.expect(constant.TokenKindOperator, constant.BraceOpen)
	var pairs []*expression.Expression

	for !p.isOperator(constant.BraceClose) {
		if len(pairs) > 0 {
			p.expect(constant.TokenKindOperator, constant.CommaSign)
		}

		if p.isOperator(constant.BraceClose) {
			break
		}

		key := p.conditional()
		p.expect(constant.TokenKindOperator, constant.ColonSign)
		pairs = append(
			pairs,
			expression.New(
				constant.ExpressionKindPair,
				key.Line,
				key.Column,
				key,
				p.conditional(),
			),
		)
	}

	p.expect(constant.TokenKindOperator, constant.BraceClose)

	return positionedExpression(start, constant.ExpressionKindDict, pairs...)
}
