package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) subscript(node *expression.Expression) *expression.Expression {
	t := p.next()

	if t.Text == constant.AttributeDot {
		attribute := p.current()

		switch {
		case p.is(constant.TokenKindName, ""):
			p.next()
			result := positionedExpression(
				t,
				constant.ExpressionKindGetattr,
				node,
			)
			result.Name = attribute.Text

			return result
		case p.is(constant.TokenKindInteger, ""):
			p.next()

			return positionedExpression(
				t,
				constant.ExpressionKindGetitem,
				node,
				literal(
					attribute,
					constant.LiteralKindInteger,
					numeric(attribute.Text),
				),
			)
		}

		p.fail("expected name or number")
	}

	var arguments []*expression.Expression

	for !p.isOperator(constant.BracketClose) {
		if len(arguments) > 0 {
			p.expect(constant.TokenKindOperator, constant.CommaSign)
		}

		arguments = append(arguments, p.subscribed())
	}

	p.expect(constant.TokenKindOperator, constant.BracketClose)

	if len(arguments) == 1 {
		return positionedExpression(
			t,
			constant.ExpressionKindGetitem,
			node,
			arguments[0],
		)
	}

	return positionedExpression(
		t,
		constant.ExpressionKindGetitem,
		node,
		positionedExpression(t, constant.ExpressionKindTuple, arguments...),
	)
}
