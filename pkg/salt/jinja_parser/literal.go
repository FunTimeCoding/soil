package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/token"
)

func literal(
	t *token.Token,
	kind constant.LiteralKind,
	value string,
) *expression.Expression {
	result := positionedExpression(t, constant.ExpressionKindConstant)
	result.Literal = kind
	result.Value = value

	return result
}
