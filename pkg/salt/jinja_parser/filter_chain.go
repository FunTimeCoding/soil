package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) filterChain(
	node *expression.Expression,
) *expression.Expression {
	for {
		switch {
		case p.isOperator(constant.FilterPipe):
			node = p.filter(node)
		case p.isName(constant.KeywordTest):
			node = p.test(node)
		case p.isOperator(constant.ParenOpen):
			node = p.call(node)
		default:
			return node
		}
	}
}
