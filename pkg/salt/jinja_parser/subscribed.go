package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) subscribed() *expression.Expression {
	start := p.current()
	var bounds []*expression.Expression

	if p.isOperator(constant.ColonSign) {
		p.next()
		bounds = append(bounds, nil)
	} else {
		node := p.conditional()

		if !p.isOperator(constant.ColonSign) {
			return node
		}

		p.next()
		bounds = append(bounds, node)
	}

	bounds = append(bounds, p.sliceBound())

	if p.isOperator(constant.ColonSign) {
		p.next()
		bounds = append(bounds, p.sliceBound())
	} else {
		bounds = append(bounds, nil)
	}

	return positionedExpression(start, constant.ExpressionKindSlice, bounds...)
}
