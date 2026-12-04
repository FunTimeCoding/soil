package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) assignTarget(ends ...string) *expression.Expression {
	begin := p.position
	result := p.tuple(false, p.primary, ends...)
	items := []*expression.Expression{result}

	if result.Kind == constant.ExpressionKindTuple {
		items = result.Operands
	}

	for _, i := range items {
		if i.Kind != constant.ExpressionKindName {
			p.position = begin
			p.fail("cannot assign to this target")
		}
	}

	return result
}
