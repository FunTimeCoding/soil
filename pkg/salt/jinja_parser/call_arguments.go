package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) callArguments(target *expression.Expression) {
	p.expect(constant.TokenKindOperator, constant.ParenOpen)
	separated := false

	for !p.isOperator(constant.ParenClose) {
		if separated {
			p.expect(constant.TokenKindOperator, constant.CommaSign)

			if p.isOperator(constant.ParenClose) {
				break
			}
		}

		switch {
		case p.isOperator(constant.StarSign):
			p.next()
			target.Spread = p.expression(true)
		case p.isOperator(constant.DoubleStar):
			p.next()
			target.KeywordSpread = p.expression(true)
		case p.is(constant.TokenKindName, "") &&
			p.isAhead(1, constant.TokenKindOperator, constant.AssignSign):
			key := p.next()
			p.next()
			k := at(key, constant.ExpressionKindKeyword, p.expression(true))
			k.Name = key.Text
			target.Keywords = append(target.Keywords, k)
		default:
			target.Operands = append(target.Operands, p.expression(true))
		}

		separated = true
	}

	p.expect(constant.TokenKindOperator, constant.ParenClose)
}
