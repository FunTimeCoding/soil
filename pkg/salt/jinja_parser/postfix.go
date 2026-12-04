package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) postfix(node *expression.Expression) *expression.Expression {
	for {
		switch {
		case p.isOperator(constant.AttributeDot),
			p.isOperator(constant.BracketOpen):
			node = p.subscript(node)
		case p.isOperator(constant.ParenOpen):
			node = p.call(node)
		default:
			return node
		}
	}
}
