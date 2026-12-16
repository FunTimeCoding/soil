package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) name() *expression.Expression {
	t := p.next()

	switch t.Text {
	case constant.TrueLower, constant.TrueTitle:
		return literal(t, constant.LiteralKindBoolean, constant.TrueLower)
	case constant.FalseLower, constant.FalseTitle:
		return literal(t, constant.LiteralKindBoolean, constant.FalseLower)
	case constant.NoneLower, constant.NoneTitle:
		return literal(t, constant.LiteralKindNone, "")
	}

	result := positionedExpression(t, constant.ExpressionKindName)
	result.Name = t.Text

	return result
}
