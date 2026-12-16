package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) tuple(
	parenthesized bool,
	item func() *expression.Expression,
	ends ...string,
) *expression.Expression {
	start := p.current()
	var items []*expression.Expression
	isTuple := false

	for {
		if len(items) > 0 {
			p.expect(constant.TokenKindOperator, constant.CommaSign)
		}

		if p.tupleEnd(ends) {
			break
		}

		items = append(items, item())

		if !p.isOperator(constant.CommaSign) {
			break
		}

		isTuple = true
	}

	if !isTuple {
		if len(items) > 0 {
			return items[0]
		}

		if !parenthesized {
			p.fail("expected an expression")
		}
	}

	return positionedExpression(start, constant.ExpressionKindTuple, items...)
}
