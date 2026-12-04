package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) sliceBound() *expression.Expression {
	if p.isOperator(constant.ColonSign) ||
		p.isOperator(constant.BracketClose) ||
		p.isOperator(constant.CommaSign) {
		return nil
	}

	return p.expression(true)
}
