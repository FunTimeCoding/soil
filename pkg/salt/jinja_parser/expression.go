package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/types/expression"

func (p *Parser) expression(conditional bool) *expression.Expression {
	if conditional {
		return p.conditional()
	}

	return p.or()
}
