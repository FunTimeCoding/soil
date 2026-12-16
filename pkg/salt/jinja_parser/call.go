package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) call(node *expression.Expression) *expression.Expression {
	result := positionedExpression(
		p.current(),
		constant.ExpressionKindCall,
		node,
	)
	p.callArguments(result)

	return result
}
